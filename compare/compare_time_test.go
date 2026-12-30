package compare

import (
	"testing"
	"time"

	"github.com/duke-git/lancet/v2/internal"
)

func TestCompareTimeOutOfNanoRange(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestCompareTimeOutOfNanoRange")

	times := []time.Time{
		{},
		time.Date(1500, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(1700, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 1, 0, 0, 0, 1, time.UTC),
		time.Date(3000, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	for i, a := range times {
		for j, b := range times {
			assert.Equal(i == j, Equal(a, b))
			assert.Equal(i < j, LessThan(a, b))
			assert.Equal(i > j, GreaterThan(a, b))
			assert.Equal(i <= j, LessOrEqual(a, b))
			assert.Equal(i >= j, GreaterOrEqual(a, b))
		}
	}
}
