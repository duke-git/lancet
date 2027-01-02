package netutil

import (
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestStructToUrlValuesNil(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestStructToUrlValuesNil")

	type query struct {
		Id   int      `json:"id"`
		Name *string  `json:"name"`
		Tags []string `json:"tags"`
	}

	values, err := StructToUrlValues(query{Id: 1})
	assert.IsNil(err)
	assert.Equal("id=1", values.Encode())

	name := ""
	values, err = StructToUrlValues(query{Id: 1, Name: &name})
	assert.IsNil(err)
	assert.Equal("id=1&name=", values.Encode())
}
