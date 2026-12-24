package gofakeit

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"testing"
)

type strTyp string

func (t strTyp) Fake(faker *Faker) (any, error) {
	return faker.FirstName(), nil
}

type strTypPtr string

func (t *strTypPtr) Fake(faker *Faker) (any, error) {
	return strTypPtr("hello test ptr"), nil
}

type testStruct1 struct {
	B string `fake:"{firstname}"`
}

type testStruct2 struct {
	B strTyp
}

func TestIsFakeable(t *testing.T) {
	var t1 testStruct2
	var t2 *testStruct2
	var t3 strTyp
	var t4 *strTyp
	var t5 strTypPtr
	var t6 *strTypPtr

	if isFakeable(reflect.ValueOf(t1).Type()) {
		t.Errorf("expected testStruct2 not to be fakeable")
	}

	if isFakeable(reflect.ValueOf(t2).Type()) {
		t.Errorf("expected *testStruct2 not to be fakeable")
	}

	if !isFakeable(reflect.ValueOf(t3).Type()) {
		t.Errorf("expected strTyp to be fakeable")
	}

	if !isFakeable(reflect.ValueOf(t4).Type()) {
		t.Errorf("expected *strTyp to be fakeable")
	}

	if !isFakeable(reflect.ValueOf(t5).Type()) {
		t.Errorf("expected strTypPtr to be fakeable")
	}

	if !isFakeable(reflect.ValueOf(t6).Type()) {
		t.Errorf("expected *strTypPtr to be fakeable")
	}
}

func ExampleFakeable() {
	var t1 testStruct1
	var t2 testStruct1
	var t3 testStruct2
	var t4 testStruct2
	New(314).Struct(&t1)
	New(314).Struct(&t2)
	New(314).Struct(&t3)
	New(314).Struct(&t4)

	fmt.Printf("%#v\n", t1)
	fmt.Printf("%#v\n", t2)
	fmt.Printf("%#v\n", t3)
	fmt.Printf("%#v\n", t4)

	// Output: gofakeit.testStruct1{B:"Bryce"}
	// gofakeit.testStruct1{B:"Bryce"}
	// gofakeit.testStruct2{B:"Bryce"}
	// gofakeit.testStruct2{B:"Bryce"}
}

type gammaFloat64 float64

func (gammaFloat64) Fake(f *Faker) (any, error) {
	alpha := 2.0

	// Generate a random value from the Gamma distribution
	var r float64
	for r == 0 {
		u := f.Float64Range(0, 1)
		v := f.Float64Range(0, 1)
		w := u * (1 - u)
		y := math.Sqrt(-2 * math.Log(w) / w)
		x := alpha * (y*v + u - 0.5)
		if x > 0 {
			r = x
		}
	}
	return gammaFloat64(r), nil
}

func ExampleFakeable_gammaFloat64() {
	f1 := New(100)

	// Fakes random values from the Gamma distribution
	var A1 gammaFloat64
	var A2 gammaFloat64
	var A3 gammaFloat64
	f1.Struct(&A1)
	f1.Struct(&A2)
	f1.Struct(&A3)

	fmt.Println(A1)
	fmt.Println(A2)
	fmt.Println(A3)

	// Output: 1.9058272589164647
	// 1.951453943304136
	// 4.336093466276675
}

type poissonInt64 int64

func (poissonInt64) Fake(faker *Faker) (any, error) {
	lambda := 15.0

	// Generate a random value from the Poisson distribution
	var k int64
	var p float64 = 1.0
	var L float64 = math.Exp(-lambda)
	for p > L {
		u := faker.Float64Range(0, 1)
		p *= u
		k++
	}
	return poissonInt64(k - 1), nil
}

type employee struct {
	Name             string `fake:"{firstname} {lastname}"`
	CallCountPerHour poissonInt64
}

func ExampleFakeable_employee() {
	f1 := New(100)

	// Fakes random values from the Gamma distribution
	var A1 employee
	var A2 employee
	var A3 employee
	f1.Struct(&A1)
	f1.Struct(&A2)
	f1.Struct(&A3)

	fmt.Printf("%#v\n", A1)
	fmt.Printf("%#v\n", A2)
	fmt.Printf("%#v\n", A3)

	// Output: gofakeit.employee{Name:"Julio Hicks", CallCountPerHour:17}
	// gofakeit.employee{Name:"Autumn Berge", CallCountPerHour:8}
	// gofakeit.employee{Name:"Mohammed Rutherford", CallCountPerHour:10}
}

// Each Fake method returns a wider type than its own
type wideInt8 int8
type wideUint8 uint8
type wideFloat32 float32

var wideFakeValue any

func (wideInt8) Fake(*Faker) (any, error)    { return wideFakeValue, nil }
func (wideUint8) Fake(*Faker) (any, error)   { return wideFakeValue, nil }
func (wideFloat32) Fake(*Faker) (any, error) { return wideFakeValue, nil }

// A value too big for the field used to wrap, 200 became -56 in an int8
func TestFakeableOverflow(t *testing.T) {
	defer func() { wideFakeValue = nil }()

	tests := []struct {
		field    any
		value    any
		want     string
		overflow bool
	}{
		{field: new(wideInt8), value: int(127), want: "127"},
		{field: new(wideInt8), value: int64(-128), want: "-128"},
		{field: new(wideInt8), value: int(200), want: "0", overflow: true},
		{field: new(wideInt8), value: int64(-129), want: "0", overflow: true},
		{field: new(wideUint8), value: uint(255), want: "255"},
		{field: new(wideUint8), value: uint64(256), want: "0", overflow: true},
		{field: new(wideFloat32), value: float64(1.5), want: "1.5"},
		{field: new(wideFloat32), value: math.Inf(1), want: "+Inf"},
		{field: new(wideFloat32), value: float64(1e39), want: "0", overflow: true},
	}

	for _, tt := range tests {
		wideFakeValue = tt.value
		err := New(11).Struct(tt.field)
		if tt.overflow != errors.Is(err, strconv.ErrRange) || (!tt.overflow && err != nil) {
			t.Errorf("%T from %v: overflow should be %v, got error %v", tt.field, tt.value, tt.overflow, err)
		}
		if got := fmt.Sprint(reflect.ValueOf(tt.field).Elem()); got != tt.want {
			t.Errorf("%T from %v: got %s, want %s", tt.field, tt.value, got, tt.want)
		}
	}
}

type nilFake struct {
	Value string
}

func (nilFake) Fake(*Faker) (any, error) { return nil, nil }

type typedNilSliceFake []int

func (typedNilSliceFake) Fake(*Faker) (any, error) { return typedNilSliceFake(nil), nil }

type typedNilMapFake map[string]int

func (typedNilMapFake) Fake(*Faker) (any, error) { return typedNilMapFake(nil), nil }

type goodFake string

func (goodFake) Fake(*Faker) (any, error) { return goodFake("ok"), nil }

func TestFakeableNilReturn(t *testing.T) {
	v := nilFake{Value: "unchanged"}
	err := New(1).Struct(&v)
	if err == nil {
		t.Fatal("expected an error for a nil Fake return, got nil")
	}
	if err.Error() != "Fake returned nil" {
		t.Fatalf("expected error %q, got %q", "Fake returned nil", err)
	}
	if v.Value != "unchanged" {
		t.Fatalf("field changed on error: got %q", v.Value)
	}
}

func TestFakeableTypedNil(t *testing.T) {
	slice := typedNilSliceFake{1, 2, 3}
	if err := New(1).Struct(&slice); err != nil {
		t.Fatalf("typed nil slice should remain valid: %v", err)
	}
	if slice != nil {
		t.Fatalf("expected nil slice, got %#v", slice)
	}

	m := typedNilMapFake{"a": 1}
	if err := New(1).Struct(&m); err != nil {
		t.Fatalf("typed nil map should remain valid: %v", err)
	}
	if m != nil {
		t.Fatalf("expected nil map, got %#v", m)
	}
}

func TestFakeableNormalStillWorks(t *testing.T) {
	v := goodFake("")
	if err := New(1).Struct(&v); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != "ok" {
		t.Fatalf("expected %q, got %q", "ok", v)
	}
}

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
