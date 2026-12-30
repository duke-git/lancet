package compare

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/duke-git/lancet/v2/internal"
)

func TestCompareNamedBasicTypes(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestCompareNamedBasicTypes")

	type status string
	type score float32
	type flag bool

	assert.Equal(true, Equal(time.Second, time.Second))
	assert.Equal(true, LessThan(time.Second, time.Minute))
	assert.Equal(true, GreaterOrEqual(time.Minute, time.Second))
	assert.Equal(true, Equal(status("ok"), status("ok")))
	assert.Equal(false, Equal(status("ok"), status("no")))
	assert.Equal(true, GreaterThan(score(2.5), score(1.5)))
	assert.Equal(true, Equal(flag(true), flag(true)))

	// the types have to match
	assert.Equal(false, Equal(status("ok"), "ok"))
	assert.Equal(false, Equal("ok", status("ok")))
	assert.Equal(false, Equal(time.Duration(1), int64(1)))

	assert.Equal(true, Equal(json.Number("1.0"), json.Number("1")))
}
