package gofakeit

import "testing"

func TestCustomFieldIncompatibleStruct(t *testing.T) {
	type point struct{ X int }
	var dst struct {
		Location point `fake:"{address}"`
	}
	if err := New(1).Struct(&dst); err == nil {
		t.Fatal("expected an error for incompatible struct types")
	}
}
