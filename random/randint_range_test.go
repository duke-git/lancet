package random

import (
	"math"
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestRandIntWideRange(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestRandIntWideRange")

	ranges := [][2]int{
		{-1, math.MaxInt},
		{math.MinInt, 0},
		{math.MinInt, math.MaxInt},
		{math.MinInt / 2, math.MaxInt/2 + 2},
	}

	for _, r := range ranges {
		for i := 0; i < 200; i++ {
			n := RandInt(r[0], r[1])
			assert.Equal(true, n >= r[0] && n < r[1])
		}
	}

	assert.Equal(3, len(RandIntSlice(3, math.MinInt, math.MaxInt)))
}
