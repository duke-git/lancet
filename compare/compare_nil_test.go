package compare

import (
	"testing"
	"time"

	"github.com/duke-git/lancet/v2/internal"
)

func TestCompareNilAndDifferentTypes(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestCompareNilAndDifferentTypes")

	assert.Equal(true, Equal(nil, nil))
	assert.Equal(false, Equal(nil, 1))
	assert.Equal(false, Equal("a", nil))
	assert.Equal(false, LessThan(nil, 1))
	assert.Equal(false, GreaterOrEqual(1, nil))

	type point struct{ X, Y int }
	assert.Equal(false, Equal(time.Now(), point{}))
	assert.Equal(false, Equal(point{}, time.Now()))
	assert.Equal(false, LessThan(time.Now(), point{}))

	assert.Equal(false, Equal([]byte("a"), []int{1}))
	assert.Equal(false, Equal([]int{1}, []byte("a")))
	assert.Equal(true, Equal([]byte("a"), []byte("a")))
}
