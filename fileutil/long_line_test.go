package fileutil

import (
	"bufio"
	"errors"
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

	// 64KB by default, also for a size that is not positive
	for _, size := range [][]int{nil, {0}, {-1}} {
		lines, err := ReadFileByLine(path, size...)
		assert.Equal(true, errors.Is(err, bufio.ErrTooLong))
		assert.Equal(0, len(lines))
	}

	lines, err := ReadFileByLine(path, 1024*1024)
	assert.IsNil(err)
	assert.Equal([]string{"first", long, "last"}, lines)

	// the size can also be lower than the default, and counts the line break
	short := filepath.Join(t.TempDir(), "short.txt")
	assert.IsNil(os.WriteFile(short, []byte("first\nlast"), 0644))
	lines, err = ReadFileByLine(short, 6)
	assert.IsNil(err)
	assert.Equal([]string{"first", "last"}, lines)
	_, err = ReadFileByLine(short, 5)
	assert.Equal(true, errors.Is(err, bufio.ErrTooLong))
}
