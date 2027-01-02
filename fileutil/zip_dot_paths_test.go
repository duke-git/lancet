package fileutil

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSafeFilepathJoinDotPrefixedNames(t *testing.T) {
	root := t.TempDir()
	dest := filepath.Join(root, "destination")
	for _, name := range []string{"..notes", "..cache/item.txt", "...notes", "nested/..notes", "safe/../..notes"} {
		t.Run("valid/"+name, func(t *testing.T) {
			got, err := safeFilepathJoin(dest, name)
			want := filepath.Join(dest, filepath.Clean(name))
			if err != nil || got != want {
				t.Fatalf("join %q = %q, %v; want %q", name, got, err, want)
			}
		})
	}
	invalid := []string{"..", "../escape.txt", `..\escape.txt`, "safe/../../escape.txt", filepath.Join(root, "absolute.txt")}
	if runtime.GOOS == "windows" {
		invalid = append(invalid, "...", ".. ", "... ", ".. .", ".../escape.txt",
			"..notes/.. /escape.txt", "..notes/.. /.. /escape.txt", "..notes/.../escape.txt", "..notes/ . /escape.txt")
	}
	for _, name := range invalid {
		t.Run("invalid/"+name, func(t *testing.T) {
			if got, err := safeFilepathJoin(dest, name); err == nil {
				t.Fatalf("unsafe path %q accepted as %q", name, got)
			}
		})
	}
}

func TestUnZipAcceptsDotPrefixedNames(t *testing.T) {
	root := t.TempDir()
	archive := filepath.Join(root, "hidden.zip")
	files := map[string]string{"..notes": "notes", "..cache/item.txt": "cache", "nested/..notes": "nested", "...notes": "three dots"}
	entries := make(map[string]string)
	for name, content := range files {
		entries[name] = content
	}
	entries["..empty/"] = ""
	writeDotPathArchive(t, archive, entries)
	out := filepath.Join(root, "out")
	if err := UnZip(archive, out); err != nil {
		t.Fatal(err)
	}
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(name)))
		if err != nil || string(got) != want {
			t.Errorf("extract %q = %q, %v; want %q", name, got, err, want)
		}
	}
	if info, err := os.Stat(filepath.Join(out, "..empty")); err != nil || !info.IsDir() {
		t.Fatalf("empty directory missing: %v", err)
	}
}

func TestZipRoundTripsEmptyDotPrefixedDirectory(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src")
	if err := os.MkdirAll(filepath.Join(src, "..cache"), 0755); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(root, "empty-hidden.zip")
	if err := Zip(src, archive); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "out")
	if err := UnZip(archive, out); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Join(out, "..cache")); err != nil || !info.IsDir() {
		t.Fatalf("empty dot-prefixed directory was lost: %v", err)
	}
}

func TestUnZipStillRejectsParentTraversal(t *testing.T) {
	names := []string{"../sentinel.txt"}
	if runtime.GOOS == "windows" {
		names = append(names, ".. /sentinel.txt", ".../sentinel.txt", "..notes/.. /.. /sentinel.txt")
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			sentinel := filepath.Join(root, "sentinel.txt")
			if err := os.WriteFile(sentinel, []byte("keep"), 0600); err != nil {
				t.Fatal(err)
			}
			archive := filepath.Join(root, "parent.zip")
			writeDotPathArchive(t, archive, map[string]string{name: "overwrite"})
			if err := UnZip(archive, filepath.Join(root, "out")); err == nil {
				t.Fatal("parent traversal was accepted")
			}
			got, err := os.ReadFile(sentinel)
			if err != nil || string(got) != "keep" {
				t.Fatalf("sentinel changed: %q, %v", got, err)
			}
		})
	}
}

func writeDotPathArchive(t *testing.T, path string, entries map[string]string) {
	t.Helper()
	var buffer bytes.Buffer
	w := zip.NewWriter(&buffer)
	for name, content := range entries {
		header := &zip.FileHeader{Name: name, Method: zip.Store}
		if strings.HasSuffix(name, "/") {
			header.SetMode(os.ModeDir | 0755)
		}
		entry, err := w.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(entry, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buffer.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
