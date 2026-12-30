package xerror

import (
	"errors"
	"fmt"
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestValuesThroughWrappedErrors(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestValuesThroughWrappedErrors")

	inner := New("not found").With("id", 1).With("level", "inner")
	outer := Wrap(fmt.Errorf("load user: %w", inner), "request failed").With("level", "outer")

	assert.Equal(map[string]any{"id": 1, "level": "outer"}, outer.Values())
	assert.Equal(map[string]any{}, Wrap(errors.New("other")).Values())
}
