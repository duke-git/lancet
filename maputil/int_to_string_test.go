package maputil

import (
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestMapIntToString(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestMapIntToString")

	type user struct {
		Id   string `json:"id"`
		Data []byte `json:"data"`
	}

	var u user
	assert.IsNotNil(MapToStruct(map[string]any{"id": 65}, &u))
	assert.IsNotNil(MapTo(map[string]any{"id": uint8(65)}, &u))
	assert.Equal("", u.Id)

	var s string
	assert.IsNotNil(MapTo(65, &s))
	assert.Equal("", s)

	var users []user
	assert.IsNotNil(MapTo([]map[string]any{{"id": 65}}, &users))

	// other conversions still work
	assert.IsNil(MapToStruct(map[string]any{"id": []byte("a1"), "data": "b2"}, &u))
	assert.Equal(user{Id: "a1", Data: []byte("b2")}, u)
}
