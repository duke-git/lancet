package fileutil

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestZipAndAppendUsePortableEntryNames(t *testing.T) {
	for _, name := range []string{"source.txt", "source with spaces.txt", "源.txt"} {
		for _, appendEntry := range []bool{false, true} {
			operation := "Zip"
			if appendEntry {
				operation = "ZipAppendEntry"
			}
			t.Run(operation+"/"+name, func(t *testing.T) {
				root := t.TempDir()
				src := filepath.Join(root, name)
				if err := os.WriteFile(src, []byte("payload"), 0600); err != nil {
					t.Fatal(err)
				}
				archive := filepath.Join(root, "archive.zip")
				want := map[string]string{name: "payload"}
				if appendEntry {
					writeZipNameSeed(t, archive)
					want["existing.txt"] = "seed"
					if err := ZipAppendEntry(src, archive); err != nil {
						t.Fatal(err)
					}
				} else if err := Zip(src, archive); err != nil {
					t.Fatal(err)
				}
				assertPortableZipContents(t, archive, want)
			})
		}
	}
	for _, appendEntry := range []bool{false, true} {
		operation := "ZipFolder"
		if appendEntry {
			operation = "ZipAppendDirectory"
		}
		t.Run(operation, func(t *testing.T) {
			root := t.TempDir()
			src := filepath.Join(root, "bundle")
			if err := os.MkdirAll(filepath.Join(src, "nested"), 0755); err != nil {
				t.Fatal(err)
			}
			for name, content := range map[string]string{"one.txt": "one", "nested/two.txt": "two"} {
				if err := os.WriteFile(filepath.Join(src, filepath.FromSlash(name)), []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
			}
			archive := filepath.Join(root, "archive.zip")
			want := map[string]string{"one.txt": "one", "nested/two.txt": "two"}
			if appendEntry {
				writeZipNameSeed(t, archive)
				want = map[string]string{"existing.txt": "seed", "bundle/one.txt": "one", "bundle/nested/two.txt": "two"}
				if err := ZipAppendEntry(src, archive); err != nil {
					t.Fatal(err)
				}
			} else if err := Zip(src, archive); err != nil {
				t.Fatal(err)
			}
			assertPortableZipContents(t, archive, want)
		})
	}
}

func writeZipNameSeed(t *testing.T, path string) {
	t.Helper()
	var buffer bytes.Buffer
	w := zip.NewWriter(&buffer)
	entry, err := w.Create("existing.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(entry, "seed"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buffer.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}

func assertPortableZipContents(t *testing.T, path string, want map[string]string) {
	t.Helper()
	r, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	got := make(map[string]string)
	for _, entry := range r.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		reader, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, readErr := io.ReadAll(reader)
		closeErr := reader.Close()
		if readErr != nil || closeErr != nil {
			t.Fatalf("read entry: %v; close entry: %v", readErr, closeErr)
		}
		got[entry.Name] = string(content)
	}
	if len(got) != len(want) {
		t.Fatalf("ZIP entries = %v, want %v", got, want)
	}
	for name, content := range want {
		if got[name] != content {
			t.Fatalf("ZIP entries = %v, want %v", got, want)
		}
	}
	out := filepath.Join(t.TempDir(), "unpacked")
	if err := UnZip(path, out); err != nil {
		t.Fatal(err)
	}
	for name, content := range want {
		got, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(name)))
		if err != nil || string(got) != content {
			t.Errorf("round trip %q: %q, %v", name, got, err)
		}
	}
}
