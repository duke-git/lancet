package fileutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestWriteMapsToCsvMissingKeys(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestWriteMapsToCsvMissingKeys")

	path := filepath.Join(t.TempDir(), "a.csv")
	records := []map[string]any{
		{"Name": "Lili", "Age": 22},
		{"Name": "Jim"},
	}

	assert.IsNil(WriteMapsToCsv(path, records, false, ','))
	content, err := os.ReadFile(path)
	assert.IsNil(err)
	assert.Equal("Age,Name\n22,Lili\n,Jim\n", string(content))
}
