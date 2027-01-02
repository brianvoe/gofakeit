package gofakeit

import (
	"errors"
	"fmt"
	"net"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

type Basic struct {
	s string
	S string
}

type embeder struct {
	A  string
	AA []string
	embedee
}

type embedee struct {
	B  string   `fake:"{firstname}"`
	BA []string `fake:"{firstname}" fakesize:"5"`
}

type Nested struct {
	A   string
	B   *Basic
	bar *Basic
	embeder
}

type BuiltIn struct {
	Uint8   *uint8
	Uint16  *uint16
	Uint32  *uint32
	Uint64  *uint64
	Int     *int
	Int8    *int8
	Int16   *int16
	Int32   *int32
	Int64   *int64
	Float32 *float32
	Float64 *float64
	Bool    *bool
}

type Function struct {
	Number *string `fake:"#"`
	Name   *string `fake:"{firstname}"`
	Const  *string `fake:"ABC"`
}

type StrArray []string
type IntArray []int

type StructArray struct {
	Bars      []*Basic
	Builds    []BuiltIn
	Skips     []string  `fake:"skip"`
	SkipsAlt  []string  `fake:"-"`
	Strings   []string  `fake:"{firstname}" fakesize:"3"`
	SetLen    [5]string `fake:"{firstname}"`
	SubStr    [][]string
	SubStrLen [][2]string
	Empty     []*Basic    `fakesize:"0"`
	Multy     []*Function `fakesize:"3"`
	StrArray  StrArray    `fake:"{firstname}" fakesize:"3"`
	IntArray  *IntArray   `fake:"{number:1,10}" fakesize:"3"`
}

type NestedArray struct {
	NA []StructArray `fakesize:"2"`
}

// Recursive helper types for tests
type RecA struct{ B *RecB }
type RecB struct{ A *RecA }

func ExampleStruct() {
	Seed(11)

	type Bar struct {
		Name   string
		Number int
		Float  float32
	}

	type Foo struct {
		Str        string
		Int        int
		Pointer    *int
		Name       string            `fake:"{firstname}"`
		Number     string            `fake:"{number:1,10}"`
		Skip       *string           `fake:"skip"`
		SkipAlt    *string           `fake:"-"`
		Array      []string          `fakesize:"2"`
		ArrayRange []string          `fakesize:"2,6"`
		Map        map[string]string `fakesize:"2"`
		MapRange   map[string]string `fakesize:"2,4"`
		Bar        Bar
	}

	var f Foo
	Struct(&f)

	fmt.Printf("%s\n", f.Str)
	fmt.Printf("%d\n", f.Int)
	fmt.Printf("%d\n", *f.Pointer)
	fmt.Printf("%v\n", f.Name)
	fmt.Printf("%v\n", f.Number)
	fmt.Printf("%v\n", f.Skip)
	fmt.Printf("%v\n", f.SkipAlt)
	fmt.Printf("%v\n", f.Array)
	fmt.Printf("%v\n", f.ArrayRange)
	fmt.Printf("%v\n", f.Map)
	fmt.Printf("%v\n", f.MapRange)
	fmt.Printf("%+v\n", f.Bar)

	// Output: sKKbMlbxqu
	// 1365845625386394310
	// -4807952629190200905
	// Roxane
	// 10
	// <nil>
	// <nil>
	// [RWVlPmwRAe wVHB]
	// [rxXDcxFe kfvChMC KfmBwRtn]
	// map[gyJrZ:tfZAk oOEImWl:NXYnuKiGab]
	// map[WigEnVzBy:JJXMkG aHqIpyVs:UxvheGVE pYyDuWC:yzjqsX]
	// {Name:LfLRuhFRHQ Number:-3486092953229968875 Float:0.59020466}
}

func ExampleFaker_Struct() {
	fake := New(11)

	type Bar struct {
		Name   string
		Number int
		Float  float32
	}

	type Foo struct {
		Str        string
		Int        int
		Pointer    *int
		Name       string            `fake:"{firstname}"`
		Number     string            `fake:"{number:1,10}"`
		Skip       *string           `fake:"skip"`
		Array      []string          `fakesize:"2"`
		ArrayRange []string          `fakesize:"2,6"`
		Map        map[string]string `fakesize:"2"`
		MapRange   map[string]string `fakesize:"2,4"`
		Bar        Bar
	}

	var f Foo
	fake.Struct(&f)

	fmt.Printf("%s\n", f.Str)
	fmt.Printf("%d\n", f.Int)
	fmt.Printf("%d\n", *f.Pointer)
	fmt.Printf("%v\n", f.Name)
	fmt.Printf("%v\n", f.Number)
	fmt.Printf("%v\n", f.Skip)
	fmt.Printf("%v\n", f.Array)
	fmt.Printf("%v\n", f.Map)
	fmt.Printf("%v\n", f.MapRange)
	fmt.Printf("%+v\n", f.Bar)

	// Output: sKKbMlbxqu
	// 1365845625386394310
	// -4807952629190200905
	// Roxane
	// 10
	// <nil>
	// [RWVlPmwRAe wVHB]
	// map[gyJrZ:tfZAk oOEImWl:NXYnuKiGab]
	// map[WigEnVzBy:JJXMkG aHqIpyVs:UxvheGVE pYyDuWC:yzjqsX]
	// {Name:LfLRuhFRHQ Number:-3486092953229968875 Float:0.59020466}
}

func ExampleStruct_array() {
	Seed(11)

	type Foo struct {
		Bar    string
		Int    int
		Name   string  `fake:"{firstname}"`
		Number string  `fake:"{number:1,10}"`
		Skip   *string `fake:"skip"`
	}

	type FooMany struct {
		Foos       []Foo    `fakesize:"1"`
		Names      []string `fake:"{firstname}" fakesize:"3"`
		NamesRange []string `fake:"{firstname}" fakesize:"3,6"`
	}

	var fm FooMany
	Struct(&fm)

	fmt.Printf("%v\n", fm.Foos)
	fmt.Printf("%v\n", fm.Names)
	fmt.Printf("%v\n", fm.NamesRange)

	// Output: [{sKKbMlbxqu 1365845625386394310 Lesley 10 <nil>}]
	// [Roxanne Randy Daija]
	// [Edna Lance Colton Lila Rocky Danyka]
}

func ExampleFaker_Struct_array() {
	f := New(11)

	type Foo struct {
		Bar    string
		Int    int
		Name   string  `fake:"{firstname}"`
		Number string  `fake:"{number:1,10}"`
		Skip   *string `fake:"skip"`
	}

	type FooMany struct {
		Foos       []Foo    `fakesize:"1"`
		Names      []string `fake:"{firstname}" fakesize:"3"`
		NamesRange []string `fake:"{firstname}" fakesize:"3,6"`
	}

	var fm FooMany
	f.Struct(&fm)

	fmt.Printf("%v\n", fm.Foos)
	fmt.Printf("%v\n", fm.Names)
	fmt.Printf("%v\n", fm.NamesRange)

	// Output: [{sKKbMlbxqu 1365845625386394310 Lesley 10 <nil>}]
	// [Roxanne Randy Daija]
	// [Edna Lance Colton Lila Rocky Danyka]
}

func TestStructBasic(t *testing.T) {
	Seed(11)

	var basic Basic
	Struct(&basic)
	if basic.s != "" {
		t.Error("unexported field is not populated")
	}
	if basic.S == "" {
		t.Error("exported field is populated")
	}
}

func TestStructNested(t *testing.T) {
	Seed(11)

	var nested Nested
	Struct(&nested)
	if nested.A == "" {
		t.Error("exported string field is populated")
	}
	if nested.B == nil {
		t.Error("exported struct field is populated")
	}
	if nested.B.S == "" {
		t.Error("nested struct string field is not populated")
	}
	if nested.bar != nil {
		t.Error("nested struct bar should not be populated due to unexported variable")
	}
	if nested.embeder.A == "" || nested.embeder.AA == nil {
		t.Error("nested embeder fields should be populated")
	}
	if nested.embeder.embedee.B == "" || nested.embeder.embedee.BA == nil || len(nested.embeder.embedee.BA) != 5 {
		t.Error("nested embeder fields should be populated")
	}
}

func TestStructBuiltInTypes(t *testing.T) {
	Seed(11)

	var builtIn BuiltIn
	Struct(&builtIn)
	if builtIn.Uint8 == nil {
		t.Error("builtIn Uint8 was not set")
	}
	if builtIn.Uint16 == nil {
		t.Error("builtIn Uint16 was not set")
	}
	if builtIn.Uint32 == nil {
		t.Error("builtIn Uint32 was not set")
	}
	if builtIn.Uint64 == nil {
		t.Error("builtIn Uint64 was not set")
	}
	if builtIn.Int == nil {
		t.Error("builtIn int was not set")
	}
	if builtIn.Int8 == nil {
		t.Error("builtIn int8 was not set")
	}
	if builtIn.Int16 == nil {
		t.Error("builtIn int16 was not set")
	}
	if builtIn.Int32 == nil {
		t.Error("builtIn int32 was not set")
	}
	if builtIn.Int64 == nil {
		t.Error("builtIn int64 was not set")
	}
	if builtIn.Float32 == nil {
		t.Error("builtIn float32 was not set")
	}
	if builtIn.Float64 == nil {
		t.Error("builtIn float64 was not set")
	}
	if builtIn.Bool == nil {
		t.Error("builtIn bool was not set")
	}
}

func TestStructWithFunction(t *testing.T) {
	Seed(11)

	var function Function
	Struct(&function)
	if *function.Number == "" {
		t.Error("function number should set to number value")
	}
	if *function.Name == "" {
		t.Error("function name should set to name value")
	}
	if *function.Const != "ABC" {
		t.Error("function const should set to fixed value")
	}
}

func TestStructPointer(t *testing.T) {
	type Info struct {
		Person        PersonInfo  `fake:"{person}"`
		PersonPointer *PersonInfo `fake:"{person}"`
	}

	var info Info
	err := Struct(&info)
	if err != nil {
		t.Fatal(err)
	}

	if info.Person.FirstName == "" {
		t.Error("Person wasnt properly set")
	}

	if info.PersonPointer == nil {
		t.Error("PersonPointer wasnt properly set")
	}
	if info.PersonPointer.FirstName == "" {
		t.Error("PersonPointer firstname wasnt properly set")
	}
}

func TestCustomArrayType(t *testing.T) {
	Seed(11)
	AddFuncLookup("customType", Info{
		Category:    "custom",
		Description: "Random int array",
		Example:     "[1]",
		Output:      "CustomType",
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			data := make([]int, 1)
			data[0] = 42
			return data, nil
		},
	})
	defer RemoveFuncLookup("customType")

	AddFuncLookup("customByte", Info{
		Category:    "custom",
		Description: "Random byte",
		Example:     "[1]",
		Output:      "byte",
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			data := byte(42)
			return data, nil
		},
	})
	defer RemoveFuncLookup("customByte")

	type customType []int
	var wct struct {
		WithTag         customType `fake:"{customType}"`
		WithOutTag      customType
		ArrayWithTag    []customType `fake:"{customType}"`
		ArrayWithOutTag []customType
		IntSlice        []int
		Char            byte
		CharWithTag     byte `fake:"{customByte}"`
	}
	err := Struct(&wct)
	if err != nil {
		t.Error(err)
		t.FailNow()
	}

	if len(wct.WithTag) != 1 {
		t.Error("wct slice WithTag is not populated from custom function")
	}

	if wct.WithTag[0] != 42 {
		t.Errorf("wct slice WithTag: want 42, got %d", wct.WithTag[0])
	}

	if len(wct.WithOutTag) == 0 {
		t.Error("wct slice WithoutTag is not populated")
	}

	if wct.IntSlice[0] == wct.WithOutTag[0] {
		t.Error("two different slices should have different values")
	}

	if wct.ArrayWithTag[0][0] != 42 {
		t.Error("wct ArrayWithTag is not populated from custom function")
	}

	if wct.ArrayWithOutTag[0][0] == 0 {
		t.Errorf("wct ArrayWithoutTag did not set value got:%+v", wct.ArrayWithOutTag)
	}

	if len(wct.IntSlice) == 0 {
		t.Error("wct slice IntSlice is not populated")
	}

	if wct.Char == byte(0) {
		t.Error("wct Char is not populated")
	}

	if wct.CharWithTag != byte(42) {
		t.Error("wct CharWithTag is not populated from custom function")
	}
}

func TestStructArray(t *testing.T) {
	Seed(11)

	var sa StructArray
	Struct(&sa)
	if len(sa.Bars) == 0 {
		t.Error("sa slice Bars is not populated")
	}
	if len(sa.Builds) == 0 {
		t.Error("sa slice Builds is not populated")
	}
	if len(sa.Strings) != 3 {
		t.Error("sa strings should have a length of 3")
	}
	if len(sa.Strings) == 3 {
		for i, s := range sa.Strings {
			if s == "" {
				t.Errorf("sa Strings index %d was empty", i)
			}
		}
	}
	if len(sa.SetLen) != 5 {
		for i, s := range sa.SetLen {
			if s == "" {
				t.Errorf("sa SetLen index %d was empty", i)
			}
		}
	}
	if len(sa.SubStr) == 0 {
		for i, s := range sa.SubStr {
			for ii, ss := range s {
				if ss == "" {
					t.Errorf("sa SubStr index %d index %d was empty", i, ii)
				}
			}
		}
	}
	if len(sa.SubStrLen) == 0 {
		for _, s := range sa.SubStrLen {
			for _, ss := range s {
				if len(ss) != 2 {
					t.Errorf("sa SubStrLen sub length should have been 2")
				}
			}
		}
	}
	if len(sa.Empty) != 0 {
		t.Error("sa slice Empty is populated")
	}
	if len(sa.Skips) != 0 {
		t.Error("sa slice Skips is populated")
	}
	if len(sa.Multy) != 3 {
		t.Error("sa slice Multy is not fully populated")
	}
	if len(sa.StrArray) != 3 {
		t.Error("sa slice StrArray is not fully populated")
	}
	if sa.IntArray == nil || len(*sa.IntArray) != 3 {
		t.Error("sa slice IntArray is not fully populated")
	}
}

func TestStructKeepsSkippedFieldsInExistingElements(t *testing.T) {
	type row struct {
		ID   int    `fake:"skip"`
		Code string `fake:"-"`
		Name string `fake:"updated"`
	}
	first := &row{ID: 1, Code: "one"}
	data := struct {
		Rows  []*row
		Fixed [1]row
	}{
		Rows:  []*row{first, nil},
		Fixed: [1]row{{ID: 2, Code: "two"}},
	}
	if err := New(11).Struct(&data); err != nil {
		t.Fatal(err)
	}
	if data.Rows[0] != first || *first != (row{ID: 1, Code: "one", Name: "updated"}) {
		t.Errorf("existing row = %+v, want first row updated in place", data.Rows[0])
	}
	if data.Rows[1] == nil || data.Rows[1].Name != "updated" {
		t.Errorf("nil row was not populated: %+v", data.Rows[1])
	}
	if data.Fixed[0] != (row{ID: 2, Code: "two", Name: "updated"}) {
		t.Errorf("fixed row lost its skipped fields: %+v", data.Fixed[0])
	}
}

func TestStructNestedArray(t *testing.T) {
	Seed(11)

	var na NestedArray
	Struct(&na)
	if len(na.NA) != 2 {
		t.Error("na slice NA is not populated")
	}
	for _, elem := range na.NA {
		if len(elem.Builds) == 0 {
			t.Error("a slice Builds is not populated")
		}
		if len(elem.Empty) != 0 {
			t.Error("a slice Empty is populated")
		}
		if len(elem.Skips) != 0 {
			t.Error("a slice Empty is populated")
		}
		if len(elem.Multy) != 3 {
			t.Error("a slice Multy is not fully populated")
		}
	}
}

func TestStructToInt(t *testing.T) {
	Seed(11)

	var si struct {
		Int         int
		IntConst    int8  `fake:"-123"`
		IntGenerate int64 `fake:"{number:1,10}"`
	}
	Struct(&si)
	if si.Int == 0 {
		t.Error("Int should be an actual number greater than 0")
	}
	if si.IntConst != -123 {
		t.Errorf("IntConst should be -123 and instead got %d", si.IntConst)
	}
	if si.IntGenerate == 0 || si.IntGenerate > 10 {
		t.Errorf("IntGenerate should be between 1-10 but got %d", si.IntGenerate)
	}
}

func TestStructToUint(t *testing.T) {
	Seed(11)

	var su struct {
		Uint         uint
		UintConst    uint8  `fake:"123"`
		UintGenerate uint64 `fake:"{number:1,10}"`
	}
	Struct(&su)
	if su.Uint == 0 {
		t.Error("Uint should be an actual number greater than 0")
	}
	if su.UintConst != 123 {
		t.Errorf("UintConst should be 123 and instead got %d", su.UintConst)
	}
	if su.UintGenerate == 0 || su.UintGenerate > 10 {
		t.Errorf("UintGenerate should be between 1-10 but got %d", su.UintGenerate)
	}
}

func TestStructToFloat(t *testing.T) {
	Seed(11)

	var sf struct {
		Float         float32
		FloatConst    float64 `fake:"123.456789"`
		FloatGenerate float32 `fake:"{latitude}"`
	}
	Struct(&sf)
	if sf.Float == 0 {
		t.Error("Float should be an actual number greater than 0")
	}
	if sf.FloatConst != 123.456789 {
		t.Errorf("FloatConst should be 123.456.789 and instead got %f", sf.FloatConst)
	}
	if sf.FloatGenerate != 87.473328 {
		t.Errorf("FloatGenerate should be 31.477726 but got %f", sf.FloatGenerate)
	}
}

func TestStructNumericTagOverflow(t *testing.T) {
	f := New(11)

	signed := struct {
		Value int8 `fake:"{number:128,128}"`
	}{Value: 7}
	if err := f.Struct(&signed); !errors.Is(err, strconv.ErrRange) || signed.Value != 7 {
		t.Errorf("int8: got %v, %v; want unchanged value 7 and a range error", signed.Value, err)
	}

	unsigned := struct {
		Value uint8 `fake:"256"`
	}{Value: 7}
	if err := f.Struct(&unsigned); !errors.Is(err, strconv.ErrRange) || unsigned.Value != 7 {
		t.Errorf("uint8: got %v, %v; want unchanged value 7 and a range error", unsigned.Value, err)
	}

	decimal := struct {
		Value float32 `fake:"1e39"`
	}{Value: 7}
	if err := f.Struct(&decimal); !errors.Is(err, strconv.ErrRange) || decimal.Value != 7 {
		t.Errorf("float32: got %v, %v; want unchanged value 7 and a range error", decimal.Value, err)
	}
}

func TestStructToBool(t *testing.T) {
	Seed(11)

	var sf struct {
		Bool         bool
		BoolConst    bool `fake:"true"`
		BoolGenerate bool `fake:"{bool}"`
	}
	Struct(&sf)
	if sf.Bool == true {
		t.Error("Bool should be true got true")
	}
	if sf.BoolConst != true {
		t.Errorf("BoolConst should be true got false")
	}
	if sf.BoolGenerate != false {
		t.Errorf("Bool Generate should be %t but got %t", false, sf.BoolGenerate)
	}
}

func TestStructToDateTime(t *testing.T) {
	Seed(11)

	AddFuncLookup("datetimestatic", Info{
		Description: "A static date time",
		Example:     "2021-11-26 15:22:00",
		Output:      "time.Time",
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			// Create new static date time
			return time.Date(2021, 11, 26, 15, 22, 0, 0, time.UTC), nil
		},
	})

	var datetime struct {
		Simple               time.Time
		Tag                  time.Time `fake:"{date}"`
		TagCustom            time.Time `fake:"{datetimestatic}"`
		TagFormat            time.Time `fake:"{number:1900,1950}-12-05" format:"2006-01-02"`
		TagJavaFormat        time.Time `fake:"{number:1900,1950}-12-05" format:"yyyy-MM-dd"`
		Range                time.Time `fake:"{daterange:1970-01-01,2000-12-31,2006-01-02}" format:"yyyy-MM-dd"`
		PointerSimple        *time.Time
		PointerTag           *time.Time `fake:"{date}"`
		PointerTagCustom     *time.Time `fake:"{datetimestatic}"`
		PointerTagFormat     *time.Time `fake:"{number:1900,1950}-12-05" format:"2006-01-02"`
		PointerTagJavaFormat *time.Time `fake:"{number:1900,1950}-12-05" format:"yyyy-MM-dd"`
		PointerRange         *time.Time `fake:"{daterange:1970-01-01,2000-12-31,2006-01-02}" format:"yyyy-MM-dd"`
	}
	err := Struct(&datetime)
	if err != nil {
		t.Fatal(err)
	}

	type testCmp struct {
		name     string
		observed string
		expected string
	}

	testComparisons := []testCmp{
		{
			name:     "Simple",
			observed: datetime.Simple.String(),
			expected: "1952-11-07 04:31:13.726582492 +0000 UTC",
		},
		{
			name:     "Tag",
			observed: datetime.Tag.String(),
			expected: "1914-12-26 21:04:44 +0000 UTC",
		},
		{
			name:     "TagCustom",
			observed: datetime.TagCustom.String(),
			expected: "2021-11-26 15:22:00 +0000 UTC",
		},
		{
			name:     "TagFormat",
			observed: datetime.TagFormat.String(),
			expected: "1947-12-05 00:00:00 +0000 UTC",
		},
		{
			name:     "TagJavaFormat",
			observed: datetime.TagJavaFormat.String(),
			expected: "1946-12-05 00:00:00 +0000 UTC",
		},
		{
			name:     "Range",
			observed: datetime.Range.String(),
			expected: "1980-03-10 00:00:00 +0000 UTC",
		},
		{
			name:     "PointerSimple",
			observed: datetime.PointerSimple.String(),
			expected: "1999-05-23 07:44:55.341122669 +0000 UTC",
		},
		{
			name:     "PointerTag",
			observed: datetime.PointerTag.String(),
			expected: "1946-07-01 22:25:09 +0000 UTC",
		},
		{
			name:     "PointerTagCustom",
			observed: datetime.PointerTagCustom.String(),
			expected: "2021-11-26 15:22:00 +0000 UTC",
		},
		{
			name:     "PointerTagFormat",
			observed: datetime.PointerTagFormat.String(),
			expected: "1910-12-05 00:00:00 +0000 UTC",
		},
		{
			name:     "PointerTagJavaFormat",
			observed: datetime.PointerTagJavaFormat.String(),
			expected: "1932-12-05 00:00:00 +0000 UTC",
		},
		{
			name:     "PointerRange",
			observed: datetime.PointerRange.String(),
			expected: "1995-12-07 00:00:00 +0000 UTC",
		},
	}
	for _, c := range testComparisons {
		if c.expected != c.observed {
			t.Errorf("%s should be %s and instead got %s", c.name, c.expected, c.observed)
		}
	}

	RemoveFuncLookup("datetimestatic")
}

func TestStructNestedDateTime(t *testing.T) {
	var nested struct {
		Slice        []time.Time          `fakesize:"2"`
		PointerSlice []*time.Time         `fakesize:"2"`
		Map          map[string]time.Time `fakesize:"2"`
		Array        [2]time.Time
	}
	f := New(11)
	if err := f.Struct(&nested); err != nil {
		t.Fatal(err)
	}

	times := append(nested.Slice, nested.Array[:]...)
	for _, v := range nested.PointerSlice {
		times = append(times, *v)
	}
	for _, v := range nested.Map {
		times = append(times, v)
	}
	if len(times) != 8 {
		t.Fatalf("expected 8 times, got %d", len(times))
	}

	var slice []time.Time
	f.Slice(&slice)
	if len(slice) == 0 {
		t.Fatal("expected Slice to add times")
	}

	var single time.Time
	if err := f.Struct(&single); err != nil {
		t.Fatal(err)
	}

	for _, v := range append(append(times, slice...), single) {
		if v.IsZero() {
			t.Errorf("expected a random time, got %s", v)
		}
	}
}

// The fake and format tags of a slice or array of times are used for each time, like on a time field
func TestStructNestedDateTimeTags(t *testing.T) {
	var nested struct {
		Tag          []time.Time  `fake:"{date}" fakesize:"2"`
		PointerTag   []*time.Time `fake:"{date}" fakesize:"2"`
		Format       []time.Time  `fake:"{number:1900,1950}-12-05" format:"2006-01-02" fakesize:"2"`
		JavaFormat   [2]time.Time `fake:"{number:1900,1950}-12-05" format:"yyyy-MM-dd"`
		PointerRange []*time.Time `fake:"{daterange:1900-01-01,1950-12-31,yyyy-MM-dd}" format:"yyyy-MM-dd" fakesize:"2"`
		Past         []time.Time  `fake:"{pastdate}" fakesize:"2"`
	}
	if err := New(11).Struct(&nested); err != nil {
		t.Fatal(err)
	}

	times := map[string][]time.Time{
		"Tag": nested.Tag, "Format": nested.Format, "JavaFormat": nested.JavaFormat[:], "Past": nested.Past,
	}
	for _, v := range nested.PointerTag {
		times["PointerTag"] = append(times["PointerTag"], *v)
	}
	for _, v := range nested.PointerRange {
		times["PointerRange"] = append(times["PointerRange"], *v)
	}

	for _, name := range []string{"Tag", "PointerTag", "Format", "JavaFormat", "PointerRange", "Past"} {
		if len(times[name]) != 2 {
			t.Errorf("%s: expected 2 times, got %d", name, len(times[name]))
		}
		for _, v := range times[name] {
			if v.IsZero() {
				t.Errorf("%s: expected a random time, got %s", name, v)
			}
			switch name {
			case "Format", "JavaFormat":
				if v.Year() < 1900 || v.Year() > 1950 || v.Month() != time.December || v.Day() != 5 {
					t.Errorf("%s: expected December 5 of 1900 to 1950, got %s", name, v)
				}
			case "PointerRange":
				if v.Year() < 1900 || v.Year() > 1950 {
					t.Errorf("%s: expected a year from 1900 to 1950, got %s", name, v)
				}
			}
		}
	}

	// A value that is not a time is still an error
	var invalid struct {
		Times []time.Time `fake:"{firstname}" fakesize:"1"`
	}
	if err := New(11).Struct(&invalid); err == nil {
		t.Errorf("expected an error, got %v", invalid.Times)
	}
}

func TestStructSetSubStruct(t *testing.T) {
	Seed(11)

	type Sub struct {
		Str string
		Num int
		Flo float32
	}

	type Foo struct {
		Sub Sub `fake:"{setstruct}"`
	}

	AddFuncLookup("setstruct", Info{
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return Sub{Str: "string", Num: 123, Flo: 123.456}, nil
		},
	})

	var f Foo
	Struct(&f)

	if f.Sub.Str != "string" {
		t.Errorf("str didnt equal string, got %s", f.Sub.Str)
	}
	if f.Sub.Num != 123 {
		t.Errorf("num didnt equal 123, got %d", f.Sub.Num)
	}
	if f.Sub.Flo != 123.456 {
		t.Errorf("flo didnt equal 123.456, got %v", f.Sub.Flo)
	}

	RemoveFuncLookup("setstruct")
}

func TestStructMap(t *testing.T) {
	Seed(11)

	type Bar struct {
		Name string
	}

	type MapCustom map[string]Bar

	type Foo struct {
		MapStr       map[string]string
		MapInt       map[int]int
		MapFloat     map[float32]float32
		MapStrPtr    map[string]*string
		MapPtr       *map[string]any
		MapStruct    map[string]Bar
		MapArray     map[string][]Bar
		MapSize      map[string]string `fakesize:"20"`
		MapCustom    MapCustom
		MapCustomMap map[string]MapCustom
	}

	var f Foo
	err := Struct(&f)
	if err != nil {
		t.Fatal(err)
	}

	if len(f.MapStr) == 0 {
		t.Errorf("Map Str %+v", f.MapStr)
	}

	if len(f.MapInt) == 0 {
		t.Errorf("Map Int %+v", f.MapInt)
	}

	if len(f.MapFloat) == 0 {
		t.Errorf("Map Float %+v", f.MapFloat)
	}

	if len(f.MapStrPtr) == 0 {
		t.Errorf("Map Str Ptr %+v", f.MapStrPtr)
	}

	if len(*f.MapPtr) == 0 {
		t.Errorf("Map Ptr %+v", *f.MapPtr)
	}

	if len(f.MapStruct) == 0 {
		t.Errorf("Map Struct %+v", f.MapStruct)
	}

	if len(f.MapArray) == 0 {
		t.Errorf("Map Array %+v", f.MapArray)
	} else {
		for _, v := range f.MapArray {
			if len(v) == 0 {
				t.Errorf("Map Array Values %+v", f.MapArray)
				break
			}
		}
	}

	if len(f.MapSize) != 20 {
		t.Errorf("Map size %+v", f.MapSize)
	}

	if len(f.MapCustom) == 0 {
		t.Errorf("Map Custom %+v", f.MapCustom)
	}

	if len(f.MapCustomMap) == 0 {
		t.Errorf("Map Custom Map %+v", f.MapCustomMap)
	} else {
		for _, v := range f.MapCustomMap {
			if len(v) == 0 {
				t.Errorf("Map Custom Map Values %+v", f.MapCustomMap)
				break
			}
		}
	}
}

func TestStructSliceLoopGeneration(t *testing.T) {
	type S struct {
		A []string
	}

	s := &S{}
	for range 2 {
		if err := Struct(s); err != nil {
			t.Fatal(err)
		}
	}
}

func TestExternalCustomType(t *testing.T) {
	type Foo struct {
		IP net.IP `fake:"{netip}"`
	}

	var f Foo

	Seed(11)
	AddFuncLookup("netip", Info{
		Category:    "custom",
		Description: "Random IPv4 Address of type net.IP",
		Example:     "1.1.1.1",
		Output:      "net.IP",
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			data := net.IPv4(byte(f.IntN(256)), byte(f.IntN(256)), byte(f.IntN(256)), byte(f.IntN(256)))
			return data, nil
		},
	})
	defer RemoveFuncLookup("netip")
	Struct(&f)

	// Regex check its an IP
	reg := `^\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}$`
	matched, err := regexp.MatchString(reg, f.IP.String())
	if err != nil {
		t.Error(err)
	}

	if !matched {
		t.Errorf("IP address is not valid: %s", f.IP.String())
	}
}

func TestStructArrayWithInvalidCustomFunc(t *testing.T) {
	AddFuncLookup("customType", Info{
		Category:    "custom",
		Description: "Random int array",
		Example:     "[1]",
		Output:      "CustomType",
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			data := make([]int, 1)
			data[0] = 42
			return data, nil
		},
	})
	defer RemoveFuncLookup("customType")

	var invalidCustomTag struct {
		InvalidTag []int `fake:"{customType}"`
	}
	err := Struct(&invalidCustomTag)
	if err.Error() != `strconv.ParseInt: parsing "[42]": invalid syntax` {
		t.Error(err)
	}
}

func TestStructMapWithCustomFunction(t *testing.T) {
	AddFuncLookup("custom_map", Info{
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return map[string]string{"abc": "123"}, nil
		},
	})
	defer RemoveFuncLookup("custom_map")

	type StructMap struct {
		MapCustomFun map[string]string `fake:"{custom_map}"`
	}
	var f StructMap

	err := Struct(&f)
	if err != nil {
		t.Fatal(err)
	}

	if v, ok := f.MapCustomFun["abc"]; ok {
		if v != "123" {
			t.Errorf("value didnt equal 123, got %v", v)
		}
	} else {
		t.Errorf("map didnt contain 'abc'.")
	}
}

func TestStructBrokenFakeTag(t *testing.T) {
	type StructMap struct {
		BrokenTag map[string]string `fake:"{randomstring:[hello,world}"`
	}
	var f StructMap

	err := Struct(&f)
	if err == nil {
		t.Error("expected error")
	}

	// error should contain "missing ending ]"
	if !strings.Contains(err.Error(), "missing ending ]") {
		t.Fatal(err)
	}
}

func TestCustomFieldIncompatibleStruct(t *testing.T) {
	type point struct{ X int }
	var dst struct {
		Location point `fake:"{address}"`
	}
	if err := New(1).Struct(&dst); err == nil {
		t.Fatal("expected an error for incompatible struct types")
	}
}

func TestNilPrivateEmbeddedPointer(t *testing.T) {
	type hidden struct{ ID int }
	var dst struct {
		*hidden
		Label string `fake:"ok"`
	}
	if err := New(1).Struct(&dst); err != nil || dst.hidden != nil || dst.Label != "ok" {
		t.Fatalf("unexpected result: %+v, %v", dst, err)
	}
}

func TestStructEmbeddedUnexportedTypes(t *testing.T) {
	type id int
	type name string
	type list []int
	type dict map[string]int

	// There is no way to set these, so they are left alone like any other unexported field.
	// The int, string and pointer used to panic, the slice and map returned an error.
	number := id(5)
	dst := struct {
		id
		name
		list
		dict
		Label string `fake:"ok"`
	}{}
	if err := New(1).Struct(&dst); err != nil {
		t.Fatal(err)
	}
	if dst.id != 0 || dst.name != "" || dst.list != nil || dst.dict != nil || dst.Label != "ok" {
		t.Errorf("unexpected result: %+v", dst)
	}

	pointer := struct {
		*id
		Label string `fake:"ok"`
	}{id: &number}
	if err := New(1).Struct(&pointer); err != nil || number != 5 || pointer.Label != "ok" {
		t.Errorf("unexpected result: %d, %q, %v", number, pointer.Label, err)
	}

	// The exported fields of an embedded struct are still filled
	type base struct{ Name string }
	embedded := struct {
		base
	}{}
	if err := New(1).Struct(&embedded); err != nil || embedded.Name == "" {
		t.Errorf("unexpected result: %+v, %v", embedded, err)
	}
}

func TestNilCustomLookupResult(t *testing.T) {
	AddFuncLookup("nilcustomresult", Info{
		Generate: func(*Faker, *MapParams, *Info) (any, error) { return nil, nil },
	})
	t.Cleanup(func() { RemoveFuncLookup("nilcustomresult") })
	type item struct{ ID int }
	var dst struct {
		Item item `fake:"{nilcustomresult}"`
	}
	if err := New(1).Struct(&dst); err == nil {
		t.Fatal("expected a nil lookup result to return an error")
	}
}

func TestZeroLengthArrayField(t *testing.T) {
	var dst struct {
		Empty [0]int
		Next  string `fake:"ok"`
	}
	if err := New(1).Struct(&dst); err != nil || dst.Next != "ok" {
		t.Fatalf("Struct returned %v, next = %q", err, dst.Next)
	}
}

func TestStructNilDestination(t *testing.T) {
	type record struct{ Name string }

	f := New(1)
	var dst *record
	for _, input := range []any{nil, dst} {
		if err := f.Struct(input); err == nil {
			t.Errorf("expected an error for %#v", input)
		}
	}

	// A pointer to a nil pointer has a place to put the struct
	if err := f.Struct(&dst); err != nil || dst == nil {
		t.Fatalf("failed to populate pointer: %v, %v", dst, err)
	}
}

func TestStructRecursiveSelfPointer(t *testing.T) {
	Seed(11)

	type Node struct {
		Value string
		Next  *Node
	}

	var n Node
	if err := Struct(&n); err != nil {
		t.Fatal(err)
	}

	// Ensure it terminates and does not exceed a reasonable depth
	max := 10
	depth := 0
	cur := &n
	for cur != nil && depth <= max {
		depth++
		cur = cur.Next
	}
	if depth > max {
		t.Fatalf("recursive self-pointer exceeded max depth: %d", depth)
	}
	if n.Value == "" {
		t.Error("root node value should be populated")
	}
}

func TestStructRecursiveMutualPointer(t *testing.T) {
	Seed(11)

	var a RecA
	if err := Struct(&a); err != nil {
		t.Fatal(err)
	}

	// Walk alternating A->B->A... and ensure termination under depth guard
	max := 10
	depth := 0
	pa := &a
	for pa != nil && depth <= max {
		depth++
		if pa.B == nil {
			break
		}
		if pa.B.A == nil {
			depth++
			break
		}
		pa = pa.B.A
	}
	if depth > max {
		t.Fatalf("mutual recursion exceeded max depth: %d", depth)
	}
}

func TestStructRecursiveInCollections(t *testing.T) {
	Seed(11)

	type Tree struct {
		Label    string
		Children []*Tree          `fakesize:"2"`
		Lookup   map[string]*Tree `fakesize:"2"`
	}

	var root Tree
	if err := Struct(&root); err != nil {
		t.Fatal(err)
	}

	// Verify some data is populated
	if root.Label == "" {
		t.Error("root label should be populated")
	}
	if len(root.Children) == 0 {
		t.Error("children should be populated")
	}
	if len(root.Lookup) == 0 {
		t.Error("lookup should be populated")
	}

	// Depth-bounded traversal on first child to ensure termination
	max := 10
	depth := 0
	cur := root.Children[0]
	for cur != nil && depth <= max {
		depth++
		if len(cur.Children) == 0 {
			break
		}
		cur = cur.Children[0]
	}
	if depth > max {
		t.Fatalf("recursive collections exceeded max depth: %d", depth)
	}
}

func TestStructDateTimeUnpaddedFormat(t *testing.T) {
	cases := []struct {
		name, template, format, scan string
		fields                       int
		year, month, day             int
		hour, minute, second         int
	}{
		{name: "dash", template: "{year}-{month}-{day}", format: "2006-01-02", scan: "%d-%d-%d", fields: 3, year: 0, month: 1, day: 2, hour: -1, minute: -1, second: -1},
		{name: "dash java", template: "{year}-{month}-{day}", format: "yyyy-MM-dd", scan: "%d-%d-%d", fields: 3, year: 0, month: 1, day: 2, hour: -1, minute: -1, second: -1},
		{name: "slash", template: "{year}/{month}/{day}", format: "2006/01/02", scan: "%d/%d/%d", fields: 3, year: 0, month: 1, day: 2, hour: -1, minute: -1, second: -1},
		{name: "slash java", template: "{year}/{month}/{day}", format: "yyyy/MM/dd", scan: "%d/%d/%d", fields: 3, year: 0, month: 1, day: 2, hour: -1, minute: -1, second: -1},
		{name: "month day year", template: "{month}/{day}/{year}", format: "01/02/2006", scan: "%d/%d/%d", fields: 3, year: 2, month: 0, day: 1, hour: -1, minute: -1, second: -1},
		{name: "month day year java", template: "{month}/{day}/{year}", format: "MM/dd/yyyy", scan: "%d/%d/%d", fields: 3, year: 2, month: 0, day: 1, hour: -1, minute: -1, second: -1},
		{name: "day month year", template: "{day}/{month}/{year}", format: "02/01/2006", scan: "%d/%d/%d", fields: 3, year: 2, month: 1, day: 0, hour: -1, minute: -1, second: -1},
		{name: "day month year java", template: "{day}/{month}/{year}", format: "dd/MM/yyyy", scan: "%d/%d/%d", fields: 3, year: 2, month: 1, day: 0, hour: -1, minute: -1, second: -1},
		{name: "dots", template: "{day}.{month}.{year}", format: "02.01.2006", scan: "%d.%d.%d", fields: 3, year: 2, month: 1, day: 0, hour: -1, minute: -1, second: -1},
		{name: "dots java", template: "{day}.{month}.{year}", format: "dd.MM.yyyy", scan: "%d.%d.%d", fields: 3, year: 2, month: 1, day: 0, hour: -1, minute: -1, second: -1},
		{name: "datetime", template: "{year}-{month}-{day} {hour}:{minute}:{second}", format: "2006-01-02 15:04:05", scan: "%d-%d-%d %d:%d:%d", fields: 6, year: 0, month: 1, day: 2, hour: 3, minute: 4, second: 5},
		{name: "datetime java", template: "{year}-{month}-{day} {hour}:{minute}:{second}", format: "yyyy-MM-dd HH:mm:ss", scan: "%d-%d-%d %d:%d:%d", fields: 6, year: 0, month: 1, day: 2, hour: 3, minute: 4, second: 5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			generated, parsed := New(11), New(11)
			typ := reflect.StructOf([]reflect.StructField{{
				Name: "Date", Type: reflect.TypeFor[time.Time](),
				Tag: reflect.StructTag(fmt.Sprintf(`fake:"%s" format:"%s"`, tc.template, tc.format)),
			}})
			var february, invalidFebruary, singleMonth, singleDay bool
			var singleHour, singleMinute, singleSecond bool
			for range 1000 {
				output, err := generated.Generate(tc.template)
				if err != nil {
					t.Fatal(err)
				}
				var nums [6]int
				var n int
				switch tc.fields {
				case 3:
					n, err = fmt.Sscanf(output, tc.scan, &nums[0], &nums[1], &nums[2])
				case 6:
					n, err = fmt.Sscanf(output, tc.scan, &nums[0], &nums[1], &nums[2], &nums[3], &nums[4], &nums[5])
				default:
					t.Fatalf("unsupported field count %d", tc.fields)
				}
				if err != nil || n != tc.fields {
					t.Fatalf("invalid generated date %q: n=%d err=%v", output, n, err)
				}
				at := func(index int) int {
					if index < 0 {
						return 0
					}
					return nums[index]
				}
				year, month, day := at(tc.year), at(tc.month), at(tc.day)
				hour, minute, second := at(tc.hour), at(tc.minute), at(tc.second)
				want := time.Date(year, time.Month(month), day, hour, minute, second, 0, time.UTC)
				valid := want.Year() == year && int(want.Month()) == month && want.Day() == day &&
					want.Hour() == hour && want.Minute() == minute && want.Second() == second
				data := reflect.New(typ)
				err = parsed.Struct(data.Interface())
				got := data.Elem().Field(0).Interface().(time.Time)
				if !valid {
					if err == nil || !got.IsZero() {
						t.Fatalf("invalid date %q: got %v, error %v", output, got, err)
					}
					invalidFebruary = invalidFebruary || month == 2
					continue
				}
				if err != nil {
					t.Fatalf("valid date %q: %v", output, err)
				}
				if got.Year() != year || int(got.Month()) != month || got.Day() != day ||
					got.Hour() != hour || got.Minute() != minute || got.Second() != second || !got.Equal(want) {
					t.Fatalf("generated %q: got %v, want %v", output, got, want)
				}
				february = february || month == 2
				singleMonth = singleMonth || month < 10
				singleDay = singleDay || day < 10
				singleHour = singleHour || (tc.hour >= 0 && hour < 10)
				singleMinute = singleMinute || (tc.minute >= 0 && minute < 10)
				singleSecond = singleSecond || (tc.second >= 0 && second < 10)
			}
			if !february || !invalidFebruary || !singleMonth || !singleDay {
				t.Fatalf("missing coverage: February=%v invalid February=%v single month=%v single day=%v",
					february, invalidFebruary, singleMonth, singleDay)
			}
			if tc.hour >= 0 && (!singleHour || !singleMinute || !singleSecond) {
				t.Fatalf("missing time coverage: hour=%v minute=%v second=%v", singleHour, singleMinute, singleSecond)
			}
		})
	}
}

func TestStructDateTagWithoutFormat(t *testing.T) {
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)

	// The layout is the one the tag writes its time in
	tests := []struct {
		tag, layout string
		inRange     bool
	}{
		{tag: "{date}", layout: time.RFC3339},
		{tag: "{date:yyyy-MM-dd}", layout: "2006-01-02"},
		{tag: "{date:2006-01-02 15:04}", layout: "2006-01-02 15:04"},
		{tag: "{date:ANSIC}", layout: time.ANSIC},
		{tag: "{date:RFC1123}", layout: time.RFC1123},
		{tag: "{date:RFC3339Nano}", layout: time.RFC3339Nano},
		{tag: "{daterange}", layout: "2006-01-02"},
		{tag: "{daterange:2020-01-01,2021-01-01}", layout: "2006-01-02", inRange: true},
		{tag: "{daterange:2020-01-01,2021-01-01,yyyy-MM-dd}", layout: "2006-01-02", inRange: true},
		{tag: "{daterange:01/01/2020,01/01/2021,dd/MM/yyyy}", layout: "02/01/2006", inRange: true},
	}
	for _, tt := range tests {
		t.Run(tt.tag, func(t *testing.T) {
			typ := reflect.StructOf([]reflect.StructField{
				{Name: "Time", Type: reflect.TypeFor[time.Time](), Tag: reflect.StructTag(fmt.Sprintf(`fake:%q`, tt.tag))},
				{Name: "Pointer", Type: reflect.TypeFor[*time.Time](), Tag: reflect.StructTag(fmt.Sprintf(`fake:%q`, tt.tag))},
			})

			// The same seed gives the text that each field is parsed from
			generated, parsed := New(11), New(11)
			for range 100 {
				data := reflect.New(typ)
				if err := parsed.Struct(data.Interface()); err != nil {
					t.Fatal(err)
				}

				for i, got := range []time.Time{
					data.Elem().Field(0).Interface().(time.Time),
					*data.Elem().Field(1).Interface().(*time.Time),
				} {
					text, err := generated.Generate(tt.tag)
					if err != nil {
						t.Fatal(err)
					}
					if got.Format(tt.layout) != text {
						t.Fatalf("%s: got %v, want %s", typ.Field(i).Name, got, text)
					}
					if tt.inRange && (got.Before(start) || got.After(end)) {
						t.Fatalf("%s: %v is not between %v and %v", typ.Field(i).Name, got, start, end)
					}
				}
			}
		})
	}
}

func TestStructDateTagWithoutFormatInSlice(t *testing.T) {
	type Foo struct {
		Dates []time.Time `fake:"{daterange:2020-01-01,2021-01-01}" fakesize:"20"`
	}

	var foo Foo
	if err := New(11).Struct(&foo); err != nil {
		t.Fatal(err)
	}
	if len(foo.Dates) != 20 {
		t.Fatalf("got %d dates, want 20", len(foo.Dates))
	}
	for _, date := range foo.Dates {
		if date.Year() != 2020 && !date.Equal(time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC)) {
			t.Fatalf("%v is not between 2020-01-01 and 2021-01-01", date)
		}
	}
}

func TestStructDateTimeParsingBoundaries(t *testing.T) {
	tests := []struct {
		name, tag, format string
		want              time.Time
		wantError         bool
	}{
		{name: "issue382", tag: "1912-8-13", format: "2006-01-02", want: time.Date(1912, 8, 13, 0, 0, 0, 0, time.UTC)},
		{name: "issue382 both unpadded", tag: "1955-9-8", format: "yyyy-MM-dd", want: time.Date(1955, 9, 8, 0, 0, 0, 0, time.UTC)},
		{name: "February", tag: "2020-2-8", format: "2006-01-02", want: time.Date(2020, 2, 8, 0, 0, 0, 0, time.UTC)},
		{name: "leap day", tag: "2020-2-29", format: "2006-01-02", want: time.Date(2020, 2, 29, 0, 0, 0, 0, time.UTC)},
		{name: "slash", tag: "1912/8/13", format: "2006/01/02", want: time.Date(1912, 8, 13, 0, 0, 0, 0, time.UTC)},
		{name: "slash java", tag: "1912/10/8", format: "yyyy/MM/dd", want: time.Date(1912, 10, 8, 0, 0, 0, 0, time.UTC)},
		{name: "month day year", tag: "8/13/1912", format: "01/02/2006", want: time.Date(1912, 8, 13, 0, 0, 0, 0, time.UTC)},
		{name: "month day year java", tag: "8/13/1912", format: "MM/dd/yyyy", want: time.Date(1912, 8, 13, 0, 0, 0, 0, time.UTC)},
		{name: "day month year", tag: "13/8/1912", format: "02/01/2006", want: time.Date(1912, 8, 13, 0, 0, 0, 0, time.UTC)},
		{name: "day month year java", tag: "13/8/1912", format: "dd/MM/yyyy", want: time.Date(1912, 8, 13, 0, 0, 0, 0, time.UTC)},
		{name: "dots", tag: "13.8.1912", format: "02.01.2006", want: time.Date(1912, 8, 13, 0, 0, 0, 0, time.UTC)},
		{name: "dots java", tag: "13.8.1912", format: "dd.MM.yyyy", want: time.Date(1912, 8, 13, 0, 0, 0, 0, time.UTC)},
		{name: "unpadded time", tag: "1912-8-13 3:4:5", format: "2006-01-02 15:04:05", want: time.Date(1912, 8, 13, 3, 4, 5, 0, time.UTC)},
		{name: "unpadded time java", tag: "1912-8-13 3:4:5", format: "yyyy-MM-dd HH:mm:ss", want: time.Date(1912, 8, 13, 3, 4, 5, 0, time.UTC)},
		{name: "iso zulu", tag: "1912-8-13T3:4:5Z", format: "2006-01-02T15:04:05Z07:00", want: time.Date(1912, 8, 13, 3, 4, 5, 0, time.UTC)},
		{name: "quoted T", tag: "1912-8-13T3:4:5", format: "yyyy-MM-dd'T'HH:mm:ss", want: time.Date(1912, 8, 13, 3, 4, 5, 0, time.UTC)},
		{name: "month name", tag: "8 January 1912", format: "02 January 2006", want: time.Date(1912, 1, 8, 0, 0, 0, 0, time.UTC)},
		{name: "month name java", tag: "8 January 1912", format: "dd MMMM yyyy", want: time.Date(1912, 1, 8, 0, 0, 0, 0, time.UTC)},
		{name: "month first", tag: "January 8, 1912", format: "January 02, 2006", want: time.Date(1912, 1, 8, 0, 0, 0, 0, time.UTC)},
		{name: "month abbrev", tag: "8 Jan 1912", format: "02 Jan 2006", want: time.Date(1912, 1, 8, 0, 0, 0, 0, time.UTC)},
		{name: "month abbrev java", tag: "8 Jan 1912", format: "dd MMM yyyy", want: time.Date(1912, 1, 8, 0, 0, 0, 0, time.UTC)},
		{name: "weekday", tag: "Monday, 8 January 1912 3:4:5", format: "Monday, 02 January 2006 15:04:05", want: time.Date(1912, 1, 8, 3, 4, 5, 0, time.UTC)},
		{name: "weekday java", tag: "Monday, 8 January 1912 3:4:5", format: "EEEE, dd MMMM yyyy HH:mm:ss", want: time.Date(1912, 1, 8, 3, 4, 5, 0, time.UTC)},
		{name: "weekday abbrev java", tag: "Mon, 8 Jan 1912 3:4:5", format: "EEE, dd MMM yyyy HH:mm:ss", want: time.Date(1912, 1, 8, 3, 4, 5, 0, time.UTC)},
		{name: "microseconds and offset java", tag: "1912-08-13T03:04:05.123456+02:00", format: "yyyy-MM-dd'T'HH:mm:ss.SSSSSSXXX", want: time.Date(1912, 8, 13, 1, 4, 5, 123456000, time.UTC)},
		{name: "12 hour", tag: "1912-8-13 3:4:5 PM", format: "2006-01-02 03:04:05 PM", want: time.Date(1912, 8, 13, 15, 4, 5, 0, time.UTC)},
		{name: "12 hour java", tag: "1912-8-13 3:4:5 pm", format: "yyyy-MM-dd hh:mm:ss a", want: time.Date(1912, 8, 13, 15, 4, 5, 0, time.UTC)},
		{name: "invalid month name", tag: "31 February 2013", format: "02 January 2006", wantError: true},
		{name: "invalid February", tag: "2020-2-31", format: "2006-01-02", wantError: true},
		{name: "invalid slash", tag: "2020/2/31", format: "yyyy/MM/dd", wantError: true},
		{name: "non leap year", tag: "2019-2-29", format: "2006-01-02", wantError: true},
		{name: "missing time", tag: "1912-8-13", format: "2006-01-02 15:04:05", wantError: true},
		{name: "compact ambiguous", tag: "1912113", format: "20060102", wantError: true},
		{name: "compact padded", tag: "19120813", format: "20060102", want: time.Date(1912, 8, 13, 0, 0, 0, 0, time.UTC)},
		{name: "padded datetime", tag: "1912-08-13 03:04:05", format: "2006-01-02 15:04:05", want: time.Date(1912, 8, 13, 3, 4, 5, 0, time.UTC)},
		{name: "longer timestamp prefix", tag: "1912-08-13T03:04:05Z", format: "2006-01-02", want: time.Date(1912, 8, 13, 0, 0, 0, 0, time.UTC)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			typ := reflect.StructOf([]reflect.StructField{{
				Name: "Date", Type: reflect.TypeFor[time.Time](),
				Tag: reflect.StructTag(fmt.Sprintf(`fake:%q format:%q`, tt.tag, tt.format)),
			}})
			data := reflect.New(typ)
			err := New(11).Struct(data.Interface())
			got := data.Elem().Field(0).Interface().(time.Time)
			if (err != nil) != tt.wantError {
				t.Fatalf("got %v, error %v; want error %v", got, err, tt.wantError)
			}
			if !got.Equal(tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStructDateTimeMonthName(t *testing.T) {
	for _, format := range []string{"02 January 2006", "dd MMMM yyyy"} {
		t.Run(format, func(t *testing.T) {
			generated, parsed := New(11), New(11)
			typ := reflect.StructOf([]reflect.StructField{{
				Name: "Date", Type: reflect.TypeFor[time.Time](),
				Tag: reflect.StructTag(fmt.Sprintf(`fake:"{day} {monthstring} {year}" format:"%s"`, format)),
			}})
			var february, invalidFebruary, singleDay bool
			for range 1000 {
				output, err := generated.Generate("{day} {monthstring} {year}")
				if err != nil {
					t.Fatal(err)
				}
				want, parseErr := time.Parse("2 January 2006", output)
				data := reflect.New(typ)
				err = parsed.Struct(data.Interface())
				got := data.Elem().Field(0).Interface().(time.Time)
				if parseErr != nil {
					if err == nil || !got.IsZero() {
						t.Fatalf("invalid date %q: got %v, error %v", output, got, err)
					}
					invalidFebruary = invalidFebruary || strings.Contains(output, "February")
					continue
				}
				if err != nil {
					t.Fatalf("valid date %q: %v", output, err)
				}
				if !got.Equal(want) {
					t.Fatalf("generated %q: got %v, want %v", output, got, want)
				}
				february = february || want.Month() == time.February
				singleDay = singleDay || want.Day() < 10
			}
			if !february || !invalidFebruary || !singleDay {
				t.Fatalf("missing coverage: February=%v invalid February=%v single day=%v", february, invalidFebruary, singleDay)
			}
		})
	}
}

// The zone of a local time has no name in some places, like +0545 in Nepal and -0930 in the Marquesas
func TestStructTimeNumericZone(t *testing.T) {
	local := time.Local
	t.Cleanup(func() { time.Local = local })

	for name, offset := range map[string]int{
		"+0545": 5*60*60 + 45*60,
		"-0930": -9*60*60 - 30*60,
		"-03":   -3 * 60 * 60,
		"UTC":   0,
	} {
		time.Local = time.FixedZone(name, offset)

		var user struct {
			LastLogin time.Time  `fake:"{pastdate}"`
			Expires   *time.Time `fake:"{futuredate}"`
		}
		now := time.Now()
		if err := New(11).Struct(&user); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !user.LastLogin.Before(now) || now.Sub(user.LastLogin) > 13*time.Hour {
			t.Errorf("%s: last login %v is not in the 12 hours before %v", name, user.LastLogin, now)
		}
		if !user.Expires.After(now) || user.Expires.Sub(now) > 13*time.Hour {
			t.Errorf("%s: expires %v is not in the 12 hours after %v", name, user.Expires, now)
		}
		if _, got := user.LastLogin.Zone(); got != offset {
			t.Errorf("%s: last login has an offset of %d seconds, want %d", name, got, offset)
		}
	}
}
