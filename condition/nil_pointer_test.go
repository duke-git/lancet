package condition

import (
	"testing"
	"time"

	"github.com/duke-git/lancet/v2/internal"
)

func TestBoolNilPointer(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestBoolNilPointer")

	var deletedAt *time.Time
	assert.Equal(false, Bool(deletedAt))
	assert.Equal("active", Ternary(deletedAt, "deleted", "active"))

	now := time.Now()
	deletedAt = &now
	assert.Equal("deleted", Ternary(deletedAt, "deleted", "active"))

	var err error
	assert.Equal(false, Bool(err))
}
