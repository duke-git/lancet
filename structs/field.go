package structs

import (
	"encoding"
	"encoding/json"
<<<<<<< HEAD
	"fmt"
=======
>>>>>>> main
	"reflect"
	"strconv"

	"github.com/duke-git/lancet/v2/pointer"
)

// Field is abstract struct field for provide several high level functions
type Field struct {
	Struct
	field reflect.StructField
	tag   *Tag
}

func newField(v reflect.Value, f reflect.StructField, tagName string) *Field {
	tag := f.Tag.Get(tagName)
	field := &Field{
		field: f,
		tag:   newTag(tag),
	}
	field.rvalue = v
	field.rtype = v.Type()
	field.TagName = tagName
	return field
}

// Tag returns the value that the key in the tag string.
// Play: https://go.dev/play/p/DVrx5HvvUJr
func (f *Field) Tag() *Tag {
	return f.tag
}

// Value returns the underlying value of the field.
// Play: https://go.dev/play/p/qufYEU2o4Oi
func (f *Field) Value() any {
	return f.rvalue.Interface()
}

// IsEmbedded returns true if the given field is an embedded field.
// Play: https://go.dev/play/p/wV2PrbYm3Ec
func (f *Field) IsEmbedded() bool {
	return f.field.Anonymous || len(f.field.Index) > 1
}

// IsExported returns true if the given field is exported.
// Play: https://go.dev/play/p/csK4AXYaNbJ
func (f *Field) IsExported() bool {
	return f.field.IsExported()
}

// IsZero returns true if the given field is zero value.
// Play: https://go.dev/play/p/RzqpGISf87r
func (f *Field) IsZero() bool {
	z := reflect.Zero(f.rvalue.Type()).Interface()
	v := f.Value()
	return reflect.DeepEqual(z, v)
}

// IsNil returns true if the given field is nil value.
func (f *Field) IsNil() bool {
	v := f.Value()
	if v == nil || (reflect.ValueOf(v)).Kind() == reflect.Ptr && reflect.ValueOf(v).IsNil() {
		return true
	}

	return false
}

// Name returns the name of the given field
// Play: https://go.dev/play/p/zfIGlqsatee
func (f *Field) Name() string {
	return f.field.Name
}

// Kind returns the field's kind
// Play: https://go.dev/play/p/wg4NlcUNG5o
func (f *Field) Kind() reflect.Kind {
	return f.rvalue.Kind()
}

// IsSlice check if a struct field type is slice or not
// Play: https://go.dev/play/p/MKz4CgBIUrU
func (f *Field) IsSlice() bool {
	k := f.rvalue.Kind()
	return k == reflect.Slice
}

// IsTargetType check if a struct field type is target type or not
// Play: https://go.dev/play/p/Ig75P-agN39
func (f *Field) IsTargetType(targetType reflect.Kind) bool {
	return f.rvalue.Kind() == targetType
}

var (
	jsonMarshalerType = reflect.TypeOf((*json.Marshaler)(nil)).Elem()
	textMarshalerType = reflect.TypeOf((*encoding.TextMarshaler)(nil)).Elem()
)

// isMarshalerType reports whether a struct type, or a pointer to it,
// implements json.Marshaler or encoding.TextMarshaler.
<<<<<<< HEAD
// mapKeyString returns the key as a string. key.String() is only the value of
// the key if it is a string, for other kinds it is a text like "<int Value>".
func mapKeyString(key reflect.Value) string {
	switch key.Kind() {
	case reflect.String:
		return key.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(key.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(key.Uint(), 10)
	default:
		return fmt.Sprintf("%v", key.Interface())
	}
}

=======
>>>>>>> main
func isMarshalerType(t reflect.Type) bool {
	return t.Implements(jsonMarshalerType) ||
		t.Implements(textMarshalerType) ||
		reflect.PointerTo(t).Implements(jsonMarshalerType) ||
		reflect.PointerTo(t).Implements(textMarshalerType)
}

// mapValue covert field value to map
func (f *Field) mapValue(value any) any {
	val := pointer.ExtractPointer(value)
	v := reflect.ValueOf(val)
	var ret any

	switch v.Kind() {
	case reflect.Struct:
		// keep custom types that marshal themselves (e.g. decimal.Decimal,
		// time.Time) as-is; converting them to a nested map would drop
		// their unexported state and lose the value entirely
		if isMarshalerType(v.Type()) {
			ret = v.Interface()
			// only *T has the method (math/big.Int): keep the pointer, or
			// json.Marshal gets a copy without it and writes {}
			if !v.Type().Implements(jsonMarshalerType) && !v.Type().Implements(textMarshalerType) &&
				reflect.ValueOf(value).Kind() == reflect.Pointer {
				ret = value
			}
			break
		}
		s := New(val)
		s.TagName = f.TagName
		m, _ := s.ToMap()
		ret = m
	case reflect.Map:
		mapEl := v.Type().Elem()
		switch mapEl.Kind() {
		case reflect.Ptr, reflect.Array, reflect.Map, reflect.Slice, reflect.Chan:
			// iterate the map
			m := make(map[string]any, v.Len())
			for _, key := range v.MapKeys() {
				m[mapKeyString(key)] = f.mapValue(v.MapIndex(key).Interface())
			}
			ret = m
		default:
			ret = v.Interface()
		}
	case reflect.Slice, reflect.Array:
		sEl := v.Type().Elem()
		switch sEl.Kind() {
		case reflect.Ptr, reflect.Array, reflect.Map, reflect.Slice, reflect.Chan:
			slices := make([]any, v.Len())
			for i := 0; i < v.Len(); i++ {
				slices[i] = f.mapValue(v.Index(i).Interface())
			}
			ret = slices
		default:
			ret = v.Interface()
		}
	default:
		if v.Kind().String() != "invalid" {
			ret = v.Interface()
		}
	}
	return ret
}
