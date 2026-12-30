package fileutil

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestReadFileByLineLongLine(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestReadFileByLineLongLine")

	long := strings.Repeat("a", 200*1024)
	path := filepath.Join(t.TempDir(), "long.txt")
	assert.IsNil(os.WriteFile(path, []byte("first\n"+long+"\r\nlast"), 0644))

	lines, err := ReadFileByLine(path)
	assert.IsNil(err)
	assert.Equal([]string{"first", long, "last"}, lines)
}
