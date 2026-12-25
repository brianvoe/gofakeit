package gofakeit

import "testing"

func TestSliceNilTarget(t *testing.T) {
	f := New(1)
	f.Slice(nil)
	f.Slice((*[]int)(nil))
	var values []int
	f.Slice(&values)
	if len(values) == 0 {
		t.Fatal("expected a pointer to a nil slice to be populated")
	}
}
