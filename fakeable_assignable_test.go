package gofakeit

import "testing"

type incompatibleFakeSlice []string

func (incompatibleFakeSlice) Fake(*Faker) (any, error) {
	return []int{1}, nil
}

func TestIncompatibleFakeSlice(t *testing.T) {
	var dst struct{ Names incompatibleFakeSlice }
	if err := New(1).Struct(&dst); err == nil {
		t.Fatal("expected an error for an incompatible slice")
	}
}
