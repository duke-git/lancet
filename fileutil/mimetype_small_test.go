package fileutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestMiMeTypeSmallFile(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestMiMeTypeSmallFile")

	path := filepath.Join(t.TempDir(), "a.txt")
	assert.IsNil(os.WriteFile(path, []byte("hello world"), 0644))
	assert.Equal("text/plain; charset=utf-8", MiMeType(path))

	f, err := os.Open(path)
	assert.IsNil(err)
	defer f.Close()
	assert.Equal("text/plain; charset=utf-8", MiMeType(f))
}
