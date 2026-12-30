package maputil

import (
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestMapToOtherSource(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestMapToOtherSource")

	type user struct {
		Name string `json:"name"`
	}

	var u user
	assert.IsNil(MapTo(map[string]string{"name": "Ann"}, &u))
	assert.Equal("Ann", u.Name)

	src := map[string]any{"name": "Bob"}
	assert.IsNil(MapTo(&src, &u))
	assert.Equal("Bob", u.Name)

	assert.IsNotNil(MapTo("text", &u))
	assert.IsNotNil(MapTo([]int{1}, &u))
	assert.IsNotNil(MapTo(nil, &u))
	assert.Equal("Bob", u.Name)

	var s string
	assert.IsNotNil(MapTo(nil, &s))

	var nilUser *user
	assert.IsNotNil(MapTo(map[string]string{"name": "Ann"}, nilUser))
	assert.IsNotNil(MapTo(src, nilUser))
}
