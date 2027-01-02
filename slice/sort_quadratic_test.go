package slice

import (
	"math/rand"
	"sort"
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestSortNotQuadratic(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestSortNotQuadratic")

	const size = 2000
	inputs := map[string]func(i int) int{
		"sorted":  func(i int) int { return i },
		"reverse": func(i int) int { return size - i },
		"equal":   func(i int) int { return 1 },
		"few":     func(i int) int { return i % 3 },
		"random":  func(i int) int { return rand.Intn(size) },
	}

	for name, input := range inputs {
		data := make([]int, size)
		for i := range data {
			data[i] = input(i)
		}
		expected := append([]int{}, data...)
		sort.Ints(expected)

		asc, desc := append([]int{}, data...), append([]int{}, data...)
		Sort(asc)
		assert.Equal(expected, asc)
		Sort(desc, "desc")
		assert.Equal(expected, ReverseCopy(desc))

		calls := 0
		SortBy(data, func(a, b int) bool {
			calls++
			return a < b
		})
		assert.Equal(expected, data)
		if calls > size*50 {
			t.Errorf("%s: less was called %d times for %d elements", name, calls, size)
		}
	}
}
