package strutil

import (
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestTemplateReplaceKeepsValues(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestTemplateReplaceKeepsValues")

	data := map[string]string{
		"json": `{"a":{"b":1}}`,
		"tpl":  "{{x}}",
		"name": "Bob",
	}

	tests := []struct{ template, expected string }{
		{"data: {json}", `data: {"a":{"b":1}}`},
		{"{tpl}{name}", "{{x}}Bob"},
		{"{{name}}", "{Bob}"},
		{"{{{name}}}", "{Bob}"},
		{"{{none}} {none}", "{none} {none}"},
		{"{{}} {name}", "{} Bob"},
		{"", ""},
	}

	for _, tt := range tests {
		assert.Equal(tt.expected, TemplateReplace(tt.template, data))
	}
}
