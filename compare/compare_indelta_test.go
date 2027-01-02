package compare

import (
	"math"
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestInDeltaUnsigned(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestInDeltaUnsigned")

	assert.Equal(true, InDelta(uint(5), uint(3), 2))
	assert.Equal(true, InDelta(uint(3), uint(5), 2))
	assert.Equal(false, InDelta(uint(3), uint(6), 2))
	assert.Equal(true, InDelta(uint8(0), uint8(255), 255))

	// the difference is 200, which does not fit in an int8
	assert.Equal(false, InDelta(int8(100), int8(-100), 60))
	assert.Equal(true, InDelta(int8(-100), int8(100), 200))

	assert.Equal(false, InDelta(math.NaN(), 1, 1))
	assert.Equal(false, InDelta(1, math.NaN(), 1))
}
