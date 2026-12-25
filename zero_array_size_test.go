package gofakeit

import "testing"

func TestZeroLengthArrayField(t *testing.T) {
	var dst struct {
		Empty [0]int
		Next  string `fake:"ok"`
	}
	if err := New(1).Struct(&dst); err != nil || dst.Next != "ok" {
		t.Fatalf("Struct returned %v, next = %q", err, dst.Next)
	}
}
