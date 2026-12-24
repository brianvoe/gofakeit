package gofakeit

import "testing"

type weightedZeroSource struct{}

func (weightedZeroSource) Uint64() uint64 { return 0 }

func TestWeightedZeroDraw(t *testing.T) {
	f := NewFaker(weightedZeroSource{}, false)
	got, err := f.Weighted([]any{"never", "always"}, []float32{0, 1})
	if err != nil || got != "always" {
		t.Fatalf("Weighted returned %v, %v", got, err)
	}
}
