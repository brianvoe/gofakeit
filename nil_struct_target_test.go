package gofakeit

import "testing"

func TestStructNilDestination(t *testing.T) {
	type record struct{ Name string }
	f := New(1)
	var dst *record
	for _, input := range []any{nil, dst} {
		if err := f.Struct(input); err == nil {
			t.Errorf("expected an error for %#v", input)
		}
	}
	if err := f.Struct(&dst); err != nil || dst == nil {
		t.Fatalf("failed to populate pointer: %v, %v", dst, err)
	}
}
