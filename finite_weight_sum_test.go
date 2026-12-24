package gofakeit

import (
	"math"
	"testing"
)

func TestWeightedLargeFiniteWeights(t *testing.T) {
	f := New(1)
	options := []any{"a", "b"}
	large := []float32{math.MaxFloat32, math.MaxFloat32}
	got, err := f.Weighted(options, large)
	if err != nil {
		t.Fatal(err)
	}
	want, err := New(1).Weighted(options, []float32{1, 1})
	if err != nil || got != want {
		t.Fatalf("scaled weights gave %v, want %v (%v)", got, want, err)
	}
}
