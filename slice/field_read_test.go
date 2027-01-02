package slice

import "testing"

func TestUniqueByFieldUnreadableInputs(t *testing.T) {
	for _, input := range []any{nil, struct{ hidden string }{"value"}} {
		if _, err := UniqueByField([]any{input}, "hidden"); err == nil {
			t.Errorf("expected an error for %T", input)
		}
	}
}

func TestUniqueByFieldPromotedField(t *testing.T) {
	type Meta struct{ ID int }
	type User struct{ *Meta }

	first := User{&Meta{ID: 1}}
	got, err := UniqueByField([]User{first, {&Meta{ID: 1}}}, "ID")
	if err != nil || len(got) != 1 || got[0] != first {
		t.Fatalf("expected the first user, got %v, err %v", got, err)
	}

	if _, err := UniqueByField([]User{first, {}}, "ID"); err == nil {
		t.Error("expected an error for a nil embedded pointer")
	}
}

func TestUniqueByFieldUnhashableInputs(t *testing.T) {
	type key struct{ Part any }
	for _, input := range []any{
		struct{ ID []int }{[]int{1}},
		struct{ ID map[string]int }{map[string]int{"a": 1}},
		struct{ ID any }{[]int{1}},
		struct{ ID key }{key{Part: []int{1}}},
		struct{ ID [1]any }{[1]any{[]int{1}}},
	} {
		got, err := UniqueByField([]any{input}, "ID")
		if err == nil || got != nil {
			t.Errorf("expected an error and nil result for %T, got %v, %v", input, got, err)
		}
	}
}

func TestUniqueByFieldComparableInterfaceValues(t *testing.T) {
	type entry struct {
		ID   any
		Name string
	}
	input := []entry{{nil, "first"}, {nil, "duplicate"}, {struct{ Part any }{42}, "second"}, {struct{ Part any }{42}, "duplicate"}}
	got, err := UniqueByField(input, "ID")
	if err != nil || len(got) != 2 || got[0] != input[0] || got[1] != input[2] {
		t.Fatalf("expected first occurrence for each key, got %v, %v", got, err)
	}
}
