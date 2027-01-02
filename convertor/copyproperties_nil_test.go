package convertor

import (
	"strings"
	"testing"
)

func TestCopyPropertiesNilArguments(t *testing.T) {
	type sample struct {
		Name string `json:"name"`
	}
	const destinationError = "parameter dst should be struct pointer"
	const sourceError = "parameter src should be a struct or struct pointer"
	tests := []struct {
		name     string
		dst      any
		src      any
		wantErr  string
		wantName string
	}{
		{"nil_destination", nil, sample{Name: "source"}, destinationError, ""},
		{"nil_source", &sample{Name: "keep"}, nil, sourceError, "keep"},
		{"both_nil", nil, nil, destinationError, ""},
		{"destination_value", sample{}, sample{}, destinationError, ""},
		{"destination_other_pointer", new(int), sample{}, destinationError, ""},
		{"source_other_type", &sample{Name: "keep"}, "source", sourceError, "keep"},
		{"typed_nil_destination", (*sample)(nil), sample{}, "unable to unmarshal", ""},
		{"typed_nil_source", &sample{Name: "keep"}, (*sample)(nil), "", "keep"},
		{"struct_source", &sample{}, sample{Name: "value"}, "", "value"},
		{"pointer_source", &sample{}, &sample{Name: "pointer"}, "", "pointer"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recovered := recover(); recovered != nil {
					t.Errorf("CopyProperties panicked: %v", recovered)
				}
			}()
			err := CopyProperties(tt.dst, tt.src)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("CopyProperties returned %v", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("CopyProperties returned %v, want error containing %q", err, tt.wantErr)
			}
			if dst, ok := tt.dst.(*sample); ok && dst != nil && dst.Name != tt.wantName {
				t.Errorf("destination name = %q, want %q", dst.Name, tt.wantName)
			}
		})
	}
}
