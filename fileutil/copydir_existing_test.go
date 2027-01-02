package fileutil

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyDirRejectsExistingDestination(t *testing.T) {
	for _, kind := range []string{"empty_directory", "populated_directory", "file", "symlink"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			src, dst := filepath.Join(root, "src"), filepath.Join(root, "dst")
			if err := os.Mkdir(src, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(src, "note.txt"), []byte("source"), 0600); err != nil {
				t.Fatal(err)
			}

			preserved := filepath.Join(dst, "note.txt")
			switch kind {
			case "empty_directory", "populated_directory":
				if err := os.Mkdir(dst, 0700); err != nil {
					t.Fatal(err)
				}
			case "file":
				preserved = dst
			case "symlink":
				target := filepath.Join(root, "target")
				if err := os.Mkdir(target, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(target, dst); err != nil {
					t.Skipf("directory symlinks unavailable: %v", err)
				}
			}
			if kind != "empty_directory" {
				if err := os.WriteFile(preserved, []byte("keep destination"), 0600); err != nil {
					t.Fatal(err)
				}
			}

			if err := CopyDir(src, dst); err == nil {
				t.Error("CopyDir accepted an existing destination")
			}
			if kind == "empty_directory" {
				entries, err := os.ReadDir(dst)
				if err != nil {
					t.Fatal(err)
				}
				if len(entries) != 0 {
					t.Errorf("existing empty directory gained %d entries", len(entries))
				}
			} else {
				data, err := os.ReadFile(preserved)
				if err != nil {
					t.Fatal(err)
				}
				if string(data) != "keep destination" {
					t.Errorf("existing destination changed to %q", data)
				}
			}
		})
	}
}

func TestCopyDirCreatesNewDestination(t *testing.T) {
	for _, kind := range []string{"flat", "nested", "trailing_separator"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			src := filepath.Join(root, "src")
			if err := os.MkdirAll(filepath.Join(src, "child", "empty"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(src, "child", "note.txt"), []byte("copied"), 0600); err != nil {
				t.Fatal(err)
			}
			dst := filepath.Join(root, "dst")
			if kind != "flat" {
				dst = filepath.Join(root, "new", "parents", "dst")
			}
			if kind == "trailing_separator" {
				dst += string(os.PathSeparator)
			}
			if err := CopyDir(src, dst); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(dst, "child", "note.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != "copied" {
				t.Errorf("copied data = %q", data)
			}
			if info, err := os.Stat(filepath.Join(dst, "child", "empty")); err != nil || !info.IsDir() {
				t.Errorf("empty subdirectory missing: %v", err)
			}
		})
	}
}
