package gofakeit

import (
	"math"
	"testing"
)

func TestWeightedLargeFiniteSum(t *testing.T) {
	a, b := New(11), New(11)
	options := []any{"left", "right"}
	for i := 0; i < 20; i++ {
		want, err := a.Weighted(options, []float32{1, 1})
		if err != nil {
			t.Fatal(err)
		}
		got, err := b.Weighted(options, []float32{math.MaxFloat32, math.MaxFloat32})
		if err != nil || got != want {
			t.Fatalf("draw %d: got %v, %v, want %v", i, got, err, want)
		}
	}
}
