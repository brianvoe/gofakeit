package gofakeit

import (
	"fmt"
	"math"
	"testing"
)

func ExampleWeighted() {
	Seed(11)

	options := []any{"hello", 2, 6.9}
	weights := []float32{1, 2, 3}
	option, _ := Weighted(options, weights)

	fmt.Println(option)

	// Output: 2
}

func TestWeighted(t *testing.T) {
	percOfValue := func(options []any, option any) float32 {
		var count float32 = 0
		for _, o := range options {
			if option == o {
				count++
			}
		}

		return (count / float32(len(options))) * 100
	}

	Seed(11)
	options := []any{"hello", 2, 6.9}
	weights := []float32{1, 2, 3}

	foundOptions := []any{}
	for range 100000 {
		o, _ := Weighted(options, weights)
		foundOptions = append(foundOptions, o)
	}

	perc := percOfValue(foundOptions, "hello")
	if perc < 14 || perc > 18 {
		t.Error("hello was not in the bounds of expected range")
	}
	perc = percOfValue(foundOptions, 2)
	if perc < 30 || perc > 35 {
		t.Error("2 was not in the bounds of expected range")
	}
	perc = percOfValue(foundOptions, 6.9)
	if perc < 48 || perc > 52 {
		t.Error("6.9 was not in the bounds of expected range")
	}
}

func TestWeightedStruct(t *testing.T) {
	type weighted struct {
		S string `fake:"{weighted:[hello, 2, 6.9],[1, 2, 3]}"`
	}

	Seed(11)

	var weight weighted
	Struct(&weight)

	// Make sure it is one of the options
	if weight.S != "hello" && weight.S != "2" && weight.S != "6.9" {
		t.Error("Weighted did not return one of the options")
	}
}

// zeroSource always draws 0, the lowest value a random source can give
type zeroSource struct{}

func (zeroSource) Uint64() uint64 { return 0 }

func TestWeightedZeroDraw(t *testing.T) {
	// An option with a weight of 0 is never picked, not even by the lowest draw
	f := NewFaker(zeroSource{}, false)
	got, err := f.Weighted([]any{"never", "always"}, []float32{0, 1})
	if err != nil || got != "always" {
		t.Fatalf("Weighted returned %v, %v", got, err)
	}
}

func TestWeightedNoWeight(t *testing.T) {
	got, err := New(11).Weighted([]any{"a", "b"}, []float32{0, 0})
	if err == nil || err.Error() != "weights need to add up to more than 0" {
		t.Fatalf("Expected an error about the weights but got %v, %v", got, err)
	}
}

func BenchmarkWeighted(b *testing.B) {
	options := []any{"hello", 2, 6.9}
	weights := []float32{1, 2, 3}

	Seed(11)
	for i := 0; i < b.N; i++ {
		Weighted(options, weights)
	}
}

func TestWeightedInvalidWeights(t *testing.T) {
	f := New(1)
	for _, weights := range [][]float32{
		{-1, 2},
		{1, -0.5},
		{float32(math.NaN()), 1},
		{1, float32(math.Inf(1))},
	} {
		if _, err := f.Weighted([]any{"a", "b"}, weights); err == nil {
			t.Errorf("Weighted with weights %v: expected error, got nil", weights)
		}
	}
}
