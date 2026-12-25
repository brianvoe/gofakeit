package gofakeit

import (
	"errors"
	"fmt"
	"math"
	"net"
	"testing"
	"time"
)

// checkUniformCounts checks that every value from lo to hi came up about as often as the others:
// each count is within 5 standard deviations of len(values) / (hi - lo + 1)
func checkUniformCounts(t *testing.T, name string, lo, hi int, values []int) {
	t.Helper()

	counts := make(map[int]int)
	for _, v := range values {
		counts[v]++
	}

	n := float64(len(values))
	p := 1 / float64(hi-lo+1)
	sigma := math.Sqrt(n * p * (1 - p))
	for v := lo; v <= hi; v++ {
		if math.Abs(float64(counts[v])-n*p) > 5*sigma {
			t.Errorf("%s: %d came up %d times in %d, want about %.0f", name, v, counts[v], len(values), n*p)
		}
	}
}

// Test taking in two random int values and making sure the output is within the range
func TestRandIntRange(t *testing.T) {
	// Create a set of structs to test
	type testStruct struct {
		min, max int
	}

	// Create a set of test values
	tests := []testStruct{
		{0, 0},
		{1000, -1000},
		{minInt, maxInt},
		{minInt, minInt + 100}, // Test min
		{maxInt - 100, maxInt}, // Test max
		{maxInt - 20000, maxInt - 10000},
		{minInt + 10000, maxInt - 10000},
	}

	// Add 10000 random values to the test set
	for range 5000 {
		tests = append(tests, testStruct{
			min: randIntRange(GlobalFaker, 0, maxInt),
			max: randIntRange(GlobalFaker, 0, maxInt),
		})
	}
	for range 5000 {
		tests = append(tests, testStruct{
			min: randIntRange(GlobalFaker, minInt, 0),
			max: randIntRange(GlobalFaker, 0, maxInt),
		})
	}

	// Loop through the tests
	for _, test := range tests {
		// Get the result
		result := randIntRange(GlobalFaker, test.min, test.max)

		// Check the result
		if test.min > test.max {
			// Test if min is greater than max by reversing the check
			if result > test.min && result < test.max {
				t.Fatalf("The result should be between %d and %d. Got: %d", test.min, test.max, result)
			}
		} else if result < test.min || result > test.max {
			t.Fatalf("The result should be between %d and %d. Got: %d", test.min, test.max, result)
		}
	}
}

// Test taking in two random uint values and making sure the output is within the range
func TestRandUintRange(t *testing.T) {
	// Create a set of structs to test
	type testStruct struct {
		min, max uint
	}

	// Create a set of test values
	tests := []testStruct{
		{0, 0},
		{100000, 100},
		{minUint, maxUint},
		{minUint + 10000, maxUint - 10000},
	}

	// Add 10000 random values to the test set
	for range 5000 {
		tests = append(tests, testStruct{
			min: randUintRange(GlobalFaker, 0, maxUint),
			max: randUintRange(GlobalFaker, 0, maxUint),
		})
	}
	for range 5000 {
		tests = append(tests, testStruct{
			min: randUintRange(GlobalFaker, 0, maxUint/2),
			max: randUintRange(GlobalFaker, maxUint/2, maxUint),
		})
	}

	// Loop through the tests
	for _, test := range tests {
		// Get the result
		result := randUintRange(GlobalFaker, test.min, test.max)

		// Check the result
		if test.min > test.max {
			// Test if min is greater than max by reversing the check
			if result > test.min && result < test.max {
				t.Fatalf("The result should be between %d and %d. Got: %d", test.min, test.max, result)
			}
		} else if result < test.min || result > test.max {
			t.Fatalf("The result should be between %d and %d. Got: %d", test.min, test.max, result)
		}
	}
}

func TestRandRangeWideSpan(t *testing.T) {
	f := New(11)

	for _, bounds := range [][2]int{
		{minInt, maxInt},
		{minInt, 0},
		{-1, maxInt},
		{maxInt, minInt},
	} {
		low, high := min(bounds[0], bounds[1]), max(bounds[0], bounds[1])
		seen := map[int]bool{}
		for range 100 {
			v := f.IntRange(bounds[0], bounds[1])
			if v < low || v > high {
				t.Fatalf("IntRange(%d, %d) = %d, out of range", bounds[0], bounds[1], v)
			}
			seen[v] = true
		}
		if len(seen) < 2 {
			t.Errorf("IntRange(%d, %d) returned %d distinct values in 100 calls", bounds[0], bounds[1], len(seen))
		}
	}

	seen := map[uint]bool{}
	for range 100 {
		seen[f.UintRange(minUint, maxUint)] = true
	}
	if len(seen) < 2 {
		t.Errorf("UintRange(%d, %d) returned %d distinct values in 100 calls", minUint, maxUint, len(seen))
	}
}

func TestRandRange64WideSpan(t *testing.T) {
	f := New(11)

	for _, bounds := range [][2]int64{
		{math.MinInt64, math.MaxInt64},
		{math.MinInt64, 0},
		{-1, math.MaxInt64},
		{math.MaxInt64, math.MinInt64},
	} {
		low, high := min(bounds[0], bounds[1]), max(bounds[0], bounds[1])
		seen := map[int64]bool{}
		for range 100 {
			v := randInt64Range(f, bounds[0], bounds[1])
			if v < low || v > high {
				t.Fatalf("randInt64Range(%d, %d) = %d, out of range", bounds[0], bounds[1], v)
			}
			seen[v] = true
		}
		if len(seen) < 2 {
			t.Errorf("randInt64Range(%d, %d) returned %d distinct values in 100 calls", bounds[0], bounds[1], len(seen))
		}
	}

	seen := map[uint64]bool{}
	for range 100 {
		seen[randUint64Range(f, 0, math.MaxUint64)] = true
	}
	if len(seen) < 2 {
		t.Errorf("randUint64Range(0, %d) returned %d distinct values in 100 calls", uint64(math.MaxUint64), len(seen))
	}
}

func TestRandInt64Range(t *testing.T) {
	type testStruct struct {
		min, max int64
	}

	tests := []testStruct{
		{0, 0},
		{1000, -1000},
		{math.MinInt64, math.MaxInt64},
		{math.MinInt64, math.MinInt64 + 100}, // Test min only
		{math.MaxInt64 - 100, math.MaxInt64}, // Test max only
		{math.MaxInt64 - 20000, math.MaxInt64 - 10000},
		{math.MinInt64 + 10000, math.MaxInt64 - 10000},
		{-1000, 1000}, // span that crosses zero
	}

	for range 5000 {
		tests = append(tests, testStruct{
			min: randInt64Range(GlobalFaker, 0, math.MaxInt64),
			max: randInt64Range(GlobalFaker, 0, math.MaxInt64),
		})
	}
	for range 5000 {
		tests = append(tests, testStruct{
			min: randInt64Range(GlobalFaker, math.MinInt64, 0),
			max: randInt64Range(GlobalFaker, 0, math.MaxInt64),
		})
	}

	for _, test := range tests {
		result := randInt64Range(GlobalFaker, test.min, test.max)
		if test.min > test.max {
			if result > test.min || result < test.max {
				t.Fatalf("The result should be between %d and %d. Got: %d", test.min, test.max, result)
			}
		} else if result < test.min || result > test.max {
			t.Fatalf("The result should be between %d and %d. Got: %d", test.min, test.max, result)
		}
	}
}

func TestRandUint64Range(t *testing.T) {
	type testStruct struct {
		min, max uint64
	}

	tests := []testStruct{
		{0, 0},
		{100000, 100},
		{0, math.MaxUint64},
		{0, 100},
		{math.MaxUint64 - 100, math.MaxUint64},
		{10000, math.MaxUint64 - 10000},
	}

	for range 5000 {
		tests = append(tests, testStruct{
			min: randUint64Range(GlobalFaker, 0, math.MaxUint64),
			max: randUint64Range(GlobalFaker, 0, math.MaxUint64),
		})
	}

	for _, test := range tests {
		result := randUint64Range(GlobalFaker, test.min, test.max)
		if test.min > test.max {
			if result > test.min || result < test.max {
				t.Fatalf("The result should be between %d and %d. Got: %d", test.min, test.max, result)
			}
		} else if result < test.min || result > test.max {
			t.Fatalf("The result should be between %d and %d. Got: %d", test.min, test.max, result)
		}
	}
}
func TestGetRandValueFail(t *testing.T) {
	for _, test := range [][]string{nil, {}, {"not", "found"}, {"person", "notfound"}} {
		if getRandValue(GlobalFaker, test) != "" {
			t.Error("You should have gotten no value back")
		}
	}
}

func TestReplaceWithNumbers(t *testing.T) {
	if replaceWithNumbers(GlobalFaker, "") != "" {
		t.Error("You should have gotten an empty string")
	}
}

func BenchmarkReplaceWithNumbers(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Seed(11)
		replaceWithNumbers(GlobalFaker, "###☺#☻##☹##")
	}
}

func TestReplaceWithNumbersUnicode(t *testing.T) {
	for _, test := range []struct{ in string }{
		{"#界#世#"},
		{"☺#☻☹#"},
		{"\x80#¼#語"},
	} {
		Seed(11)
		got := replaceWithNumbers(GlobalFaker, test.in)
		if got == test.in {
			t.Errorf("got %q, want something different", got)
		}

		// Check that # were replaced with numbers
		for _, r := range got {
			if r == '#' {
				t.Errorf("got %q, want something different", got)
			}
		}
	}
}

func TestReplaceWithLetters(t *testing.T) {
	if replaceWithLetters(GlobalFaker, "") != "" {
		t.Error("You should have gotten an empty string")
	}
}

func TestReplaceWithNumbersAndLetters(t *testing.T) {
	for _, in := range []string{"", "abc", "#", "?", "#?", "?#", "###-???", "a#b?c", "#界?世#", "☺??☻##"} {
		for seed := uint64(1); seed <= 50; seed++ {
			f := New(seed)
			want := replaceWithLetters(f, replaceWithNumbers(f, in))
			got := replaceWithNumbersAndLetters(New(seed), in)
			if got != want {
				t.Errorf("seed %d: replaceWithNumbersAndLetters(%q) = %q, want %q", seed, in, got, want)
			}
		}
	}
}

func TestReplaceWithHexLetters(t *testing.T) {
	if replaceWithHexLetters(GlobalFaker, "") != "" {
		t.Error("You should have gotten an empty string")
	}
}

func TestToFixed(t *testing.T) {
	floats := [][]float64{
		{123.1234567489, 123.123456},
		{987.987654321, 987.987654},
	}

	for _, f := range floats {
		if toFixed(f[0], 6) != f[1] {
			t.Fatalf("%g did not equal %g. Got: %g", f[0], f[1], toFixed(f[0], 6))
		}
	}
}

func TestEqualSlice(t *testing.T) {
	// String Array
	if equalSliceString([]string{"a", "b"}, []string{"a"}) {
		t.Fatalf("Should have returned false because the string array are not the same")
	}
	if equalSliceString([]string{"a", "b"}, []string{"c", "d"}) {
		t.Fatalf("Should have returned false because the string array are not the same")
	}
	if !equalSliceString([]string{"a", "b"}, []string{"a", "b"}) {
		t.Fatalf("Should have returned true because the string array are the same")
	}

	// Int Array
	if equalSliceInt([]int{1, 2}, []int{1}) {
		t.Fatalf("Should have returned false because the int array are not the same")
	}
	if equalSliceInt([]int{1, 2}, []int{3, 4}) {
		t.Fatalf("Should have returned false because the int array are not the same")
	}
	if !equalSliceInt([]int{1, 2}, []int{1, 2}) {
		t.Fatalf("Should have returned true because the int array are the same")
	}

	// Interface Array
	if equalSliceInterface([]any{1, "b"}, []any{1}) {
		t.Fatalf("Should have returned false because the interface array are not the same")
	}
	if equalSliceInterface([]any{1, "b"}, []any{3, "d"}) {
		t.Fatalf("Should have returned false because the interface array are not the same")
	}
	if !equalSliceInterface([]any{1, "b", []int{1, 2}, []string{"a", "b"}}, []any{1, "b", []int{1, 2}, []string{"a", "b"}}) {
		t.Fatalf("Should have returned true because the ints array are the same")
	}
}

func TestStringInSlice(t *testing.T) {
	if stringInSlice("c", []string{"a", "b"}) {
		t.Fatalf("Should have returned true because the string is in the slice")
	}
	if !stringInSlice("a", []string{"a", "b", "c"}) {
		t.Fatalf("Should have returned true because the string is in the slice")
	}
}

func TestAnyToString(t *testing.T) {
	tests := []struct {
		input any
		want  string
	}{
		{input: 42, want: "42"},
		{input: "Hello, Go!", want: "Hello, Go!"},
		{input: 3.14, want: "3.14"},
		{input: true, want: "true"},
		{input: struct{ Name string }{Name: "John"}, want: `{"Name":"John"}`},
		{input: &struct{ Name string }{Name: "John"}, want: `{"Name":"John"}`},
		{input: errors.New("not found"), want: "not found"},
		{input: []int{1, 2, 3}, want: "[1,2,3]"},
		{input: map[string]int{"a": 1, "b": 2}, want: `{"a":1,"b":2}`},
		{input: []byte("hello world"), want: "hello world"},
		{input: time.Date(2026, 12, 20, 10, 37, 45, 243477000, time.FixedZone("", -6*3600)), want: "2026-12-20T10:37:45.243477-06:00"},
		{input: net.IPv4(192, 168, 0, 1), want: "192.168.0.1"},
		{input: nil, want: ""},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("Input: %v", test.input), func(t *testing.T) {
			got := anyToString(test.input)

			if got != test.want {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}

	// Additional tests for edge cases
	t.Run("Edge case: empty byte slice", func(t *testing.T) {
		emptyByteSlice := []byte{}
		got := anyToString(emptyByteSlice)
		want := ""

		if got != want {
			t.Errorf("got %v, want %v", got, want)
		}
	})
}

func TestAnyToStringEdgeCases(t *testing.T) {
	// Additional tests for edge cases

	// Test with a struct containing an unexported field
	type unexportedFieldStruct struct {
		unexportedField int
		ExportedField   string
	}
	unexportedStruct := unexportedFieldStruct{unexportedField: 42, ExportedField: "Hello"}
	want := `{"ExportedField":"Hello"}`
	got := anyToString(unexportedStruct)
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}

	// Test with a struct containing a nil interface field
	type nilInterfaceFieldStruct struct {
		Data any
	}
	nilInterfaceStruct := nilInterfaceFieldStruct{}
	want = `{"Data":null}`
	got = anyToString(nilInterfaceStruct)
	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestTitle(t *testing.T) {
	test := map[string]string{
		"":                     "",
		"i have a best friend": "I Have A Best Friend",
		"this is a test":       "This Is A Test",
		"I am 36 years old":    "I Am 36 Years Old",
		"whats_up":             "Whats_up",
	}

	for in, out := range test {
		if title(in) != out {
			t.Fatalf("%s did not equal %s. Got: %s", in, out, title(in))
		}
	}
}

func TestFuncLookupSplit(t *testing.T) {
	tests := map[string][]string{
		"":                  {},
		"a":                 {"a"},
		"a,b,c":             {"a", "b", "c"},
		"a, b, c":           {"a", "b", "c"},
		"[a,b,c]":           {"[a,b,c]"},
		"a,[1,2,3],b":       {"a", "[1,2,3]", "b"},
		"[1,2,3],a,[1,2,3]": {"[1,2,3]", "a", "[1,2,3]"},
		// spaces around an array
		" [a,b]":        {"[a,b]"},
		"2, [6,20]":     {"2", "[6,20]"},
		"a, [1,2,3], b": {"a", "[1,2,3]", "b"},
		"[1,2] , [3,4]": {"[1,2]", "[3,4]"},
		"[1,2],  [3,4]": {"[1,2]", "[3,4]"},
		"[1, 2, 3] ,a":  {"[1, 2, 3]", "a"},
		"a,\t[1,2]":     {"a", "[1,2]"},
	}

	for input, expected := range tests {
		values, err := funcLookupSplit(input)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(values) != len(expected) {
			t.Fatalf("%q was %q, expected %q", input, values, expected)
		}
		for i := range values {
			if values[i] != expected[i] {
				t.Fatalf("%q: expected %s got %s", input, expected[i], values[i])
			}
		}
	}
}

func TestFuncLookupSplitSpaceBeforeArray(t *testing.T) {
	// A space between the colon or a comma and an array must not change which values are picked
	for _, tmpl := range []string{"{randomstring:[a,b]}", "{randomstring: [a,b]}", "{randomstring: [ a, b ]}"} {
		seen := map[string]bool{}
		for range 200 {
			got, err := Generate(tmpl)
			if err != nil {
				t.Fatalf("%s returned an error: %v", tmpl, err)
			}
			seen[got] = true
		}
		if len(seen) != 2 || !seen["a"] || !seen["b"] {
			t.Fatalf("%s should give a and b, got %v", tmpl, seen)
		}
	}

	// dice:2, [1,6] has one die with 1 side and one with 6 sides
	sixes := 0
	for range 200 {
		got, err := Generate("{dice:2, [1,6]}")
		if err != nil {
			t.Fatalf("{dice:2, [1,6]} returned an error: %v", err)
		}
		if got == "[1 6]" {
			sixes++
		}
		if got[:3] != "[1 " {
			t.Fatalf("the first die has 1 side, got %s", got)
		}
	}
	if sixes == 0 {
		t.Fatal("the second die has 6 sides, it never rolled a 6")
	}
}
