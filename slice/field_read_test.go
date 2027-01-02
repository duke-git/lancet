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
