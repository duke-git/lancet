package structs

import (
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestToMapIntMapKeys(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestToMapIntMapKeys")

	type name string
	type data struct {
		Ints  map[int][]string  `json:"ints"`
		Uints map[uint8][]int   `json:"uints"`
		Bools map[bool][]int    `json:"bools"`
		Names map[name][]string `json:"names"`
	}

	m, err := ToMap(data{
		Ints:  map[int][]string{-1: {"a"}, 2: {"b"}},
		Uints: map[uint8][]int{1: {1}, 200: {2}},
		Bools: map[bool][]int{true: {1}, false: {2}},
		Names: map[name][]string{"x": {"a"}},
	})
	assert.IsNil(err)

	assert.Equal(map[string]any{"-1": []string{"a"}, "2": []string{"b"}}, m["ints"])
	assert.Equal(map[string]any{"1": []int{1}, "200": []int{2}}, m["uints"])
	assert.Equal(map[string]any{"true": []int{1}, "false": []int{2}}, m["bools"])
	assert.Equal(map[string]any{"x": []string{"a"}}, m["names"])
}
