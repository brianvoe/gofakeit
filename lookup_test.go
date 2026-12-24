package gofakeit

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func Example_custom() {
	Seed(11)

	AddFuncLookup("friendname", Info{
		Category:    "custom",
		Description: "Random friend name",
		Example:     "bill",
		Output:      "string",
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return RandomString([]string{"bill", "bob", "sally"}), nil
		},
	})

	type Foo struct {
		FriendName string `fake:"{friendname}"`
	}

	var f Foo
	Struct(&f)

	fmt.Printf("%s", f.FriendName)

	// Output: sally
}

func Example_custom_with_params() {
	Seed(11)

	AddFuncLookup("jumbleword", Info{
		Category:    "jumbleword",
		Description: "Take a word and jumple it up",
		Example:     "loredlowlh",
		Output:      "string",
		Params: []Param{
			{Field: "word", Type: "int", Description: "Word you want to jumble"},
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			word, err := info.GetString(m, "word")
			if err != nil {
				return nil, err
			}

			split := strings.Split(word, "")
			f.ShuffleStrings(split)
			return strings.Join(split, ""), nil
		},
	})

	type Foo struct {
		JumbleWord string `fake:"{jumbleword:helloworld}"`
	}

	var f Foo
	Struct(&f)

	fmt.Printf("%s", f.JumbleWord)

	// Output: hldoolewrl
}

func TestMapParamsGet(t *testing.T) {
	mapParams := MapParams{
		"name": []string{"bill"},
	}

	// Test get string
	val := mapParams.Get("name")
	if val[0] != "bill" {
		t.Fatalf("Expected bill but got %s", val)
	}

	// Test get from field that doesnt exist
	val = mapParams.Get("age")
	if len(val) != 0 {
		t.Fatalf("Expected empty slice but got %s", val)
	}
}

func TestMapParamsMarshalJSON(t *testing.T) {
	mp := NewMapParams()
	mp.Add("name", "billy")
	mp.Add("field", `{name: "billy"}`)

	// Test marshal into JSON
	jsonData, err := json.Marshal(mp)
	if err != nil {
		t.Fatal(err)
	}
	// t.Fatal(string(jsonData))

	// Unmarshal into MapParams
	var mapData MapParams
	err = json.Unmarshal(jsonData, &mapData)
	if err != nil {
		t.Fatal(err)
	}
	// t.Fatalf("%+v", mapData)
}

func TestMapParamsValueUnmarshalJSON(t *testing.T) {
	mapParamStr := `{"name":["billy","mister"],"nickname":"big boy","age":[10],"weight":200}`

	// Test unmarshal into MapParams
	var mapData MapParams
	err := json.Unmarshal([]byte(mapParamStr), &mapData)
	if err != nil {
		t.Fatal(err)
	}

	// Check to make sure we have the right data
	if len(mapData) != 4 {
		t.Fatalf("Expected 4 params, got %d", len(mapData))
	}

	if len(mapData["name"]) != 2 {
		t.Fatalf("Expected 2 names, got %d", len(mapData["name"]))
	} else {
		if mapData["name"][0] != "billy" {
			t.Fatalf("Expected billy, got %s", mapData["name"][0])
		}
		if mapData["name"][1] != "mister" {
			t.Fatalf("Expected mister, got %s", mapData["name"][1])
		}
	}

	if len(mapData["nickname"]) != 1 {
		t.Fatalf("Expected 1 nickname, got %d", len(mapData["nickname"]))
	} else {
		if mapData["nickname"][0] != "big boy" {
			t.Fatalf("Expected first value of nickname to be big boy but got %s", mapData["nickname"][0])
		}
	}

	if len(mapData["age"]) != 1 {
		t.Fatalf("Expected 1 age, got %d", len(mapData["age"]))
	} else {
		if mapData["age"][0] != "10" {
			t.Fatalf("Expected first value of age to be 10 but got %s", mapData["age"][0])
		}
	}

	if len(mapData["weight"]) != 1 {
		t.Fatalf("Expected 1 weight, got %d", len(mapData["weight"]))
	} else {
		if mapData["weight"][0] != "200" {
			t.Fatalf("Expected first value of weight to be 200 but got %s", mapData["weight"][0])
		}
	}
}

func TestMapParamsValueUnmarshalJSONLargeNumbers(t *testing.T) {
	// A number keeps the digits it was written with, 1000000 must not become 1e+06
	mapParamStr := `{"min":1,"max":1000000,"big":9223372036854775807,"list":[1000000,20000000],"float":2500000.5,"text":"1000000","flag":true,"obj":[{"a":1000000}]}`

	var mapData MapParams
	if err := json.Unmarshal([]byte(mapParamStr), &mapData); err != nil {
		t.Fatal(err)
	}

	expected := map[string][]string{
		"min":   {"1"},
		"max":   {"1000000"},
		"big":   {"9223372036854775807"},
		"list":  {"1000000", "20000000"},
		"float": {"2500000.5"},
		"text":  {"1000000"},
		"flag":  {"true"},
		"obj":   {`{"a":1000000}`},
	}
	for field, values := range expected {
		if !slices.Equal(mapData[field], values) {
			t.Fatalf("Expected %s to be %q but got %q", field, values, mapData[field])
		}
	}

	// And a function can read them back as numbers
	info := GetFuncLookup("number")
	value, err := info.Generate(New(0), &mapData, info)
	if err != nil {
		t.Fatalf("number with max 1000000 returned an error: %v", err)
	}
	if n := value.(int); n < 1 || n > 1000000 {
		t.Fatalf("Expected a number between 1 and 1000000 but got %d", n)
	}
}

func TestMapParamsValueUnmarshalJSONNull(t *testing.T) {
	// null is no value, inside an array it used to panic
	mapParamStr := `{"list":[null,1,null],"nulls":[null],"single":null,"text":"a"}`

	var mapData MapParams
	if err := json.Unmarshal([]byte(mapParamStr), &mapData); err != nil {
		t.Fatal(err)
	}

	expected := map[string][]string{
		"list":   {"1"},
		"nulls":  nil,
		"single": nil,
		"text":   {"a"},
	}
	for field, values := range expected {
		if !slices.Equal(mapData[field], values) {
			t.Fatalf("Expected %s to be %q but got %q", field, values, mapData[field])
		}
	}
}

func TestFieldParamsWithoutValue(t *testing.T) {
	// null, [null] and [] are no value, so the param counts as not given and the default is used.
	// Reading the param used to panic with index out of range.
	generate := func(params string) string {
		var fields []Field
		if err := json.Unmarshal([]byte(`[{"name":"n","function":"number","params":`+params+`}]`), &fields); err != nil {
			t.Fatal(err)
		}

		data, err := New(11).JSON(&JSONOptions{Type: "object", Fields: fields})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	expected := generate(`{"max":5}`)
	for _, min := range []string{`null`, `[null]`, `[]`} {
		if got := generate(`{"min":` + min + `,"max":5}`); got != expected {
			t.Errorf("Expected min %s to give %s but got %s", min, expected, got)
		}
	}
}

func TestMapParamsObjectValue(t *testing.T) {
	var params MapParams
	if err := json.Unmarshal([]byte(`{"settings":{"enabled":true}}`), &params); err != nil {
		t.Fatal(err)
	}

	info := Info{Params: []Param{{Field: "settings", Type: "map[string]any"}}}
	got, err := info.GetMap(&params, "settings")
	if err != nil || got["enabled"] != true {
		t.Fatalf("GetMap returned %#v, %v", got, err)
	}
}

func TestGetAnyJSONObject(t *testing.T) {
	info := Info{Params: []Param{{Field: "data", Type: "any"}}}
	params := MapParams{"data": {`{"key":"value"}`}}

	got, err := info.GetAny(&params, "data")
	obj, ok := got.(map[string]any)
	if err != nil || !ok || obj["key"] != "value" {
		t.Fatalf("GetAny returned %#v, %v", got, err)
	}
}

func TestEmptyListDefault(t *testing.T) {
	param := func(paramType string) *Info {
		return &Info{Params: []Param{{Field: "value", Type: paramType, Default: "[]"}}}
	}

	// For a list the default [] is an empty list
	ints, err := param("[]int").GetIntArray(nil, "value")
	if err != nil || len(ints) != 0 {
		t.Errorf("GetIntArray returned %v, %v", ints, err)
	}
	strs, err := param("[]string").GetStringArray(nil, "value")
	if err != nil || len(strs) != 0 {
		t.Errorf("GetStringArray returned %q, %v", strs, err)
	}

	// Any other param has no list to be empty, reading it used to panic with index out of range
	str, err := param("string").GetString(nil, "value")
	if err != nil || str != "" {
		t.Errorf("GetString returned %q, %v", str, err)
	}
	if got, err := param("int").GetInt(nil, "value"); err == nil {
		t.Errorf("Expected GetInt to return an error but got %v", got)
	}
	if got, err := param("map[string]any").GetMap(nil, "value"); err == nil {
		t.Errorf("Expected GetMap to return an error but got %v", got)
	}
}

func TestNativeLookupBounds(t *testing.T) {
	if strconv.IntSize != 32 {
		t.Skip("requires 32-bit int")
	}
	info := Info{Params: []Param{{Field: "n", Type: "int"}}}
	p := MapParams{"n": {"2147483648"}}
	if _, err := info.GetInt(&p, "n"); err == nil {
		t.Error("GetInt accepted an overflowing input")
	}
	if _, err := info.GetIntArray(&p, "n"); err == nil {
		t.Error("GetIntArray accepted an overflowing input")
	}
	p["n"] = MapParamsValue{"4294967296"}
	if _, err := info.GetUint(&p, "n"); err == nil {
		t.Error("GetUint accepted an overflowing input")
	}
	if _, err := info.GetUintArray(&p, "n"); err == nil {
		t.Error("GetUintArray accepted an overflowing input")
	}
}

func TestMapParamsValueUnmarshalJSONFloatNumbers(t *testing.T) {
	// A number with a decimal point or an exponent is written out in full,
	// so a whole number like 1.0 (Python's json.dumps writes floats this way) still reads as an int
	mapParamStr := `{"min":1.0,"max":1e3,"neg":-2.50,"small":1.5e-7,"big":1E+21,"list":[10.0,2e2]}`

	var mapData MapParams
	if err := json.Unmarshal([]byte(mapParamStr), &mapData); err != nil {
		t.Fatal(err)
	}

	expected := map[string][]string{
		"min":   {"1"},
		"max":   {"1000"},
		"neg":   {"-2.5"},
		"small": {"0.00000015"},
		"big":   {"1000000000000000000000"},
		"list":  {"10", "200"},
	}
	for field, values := range expected {
		if !slices.Equal(mapData[field], values) {
			t.Fatalf("Expected %s to be %q but got %q", field, values, mapData[field])
		}
	}

	// number takes int params, 1.0 and 1e3 must parse as ints
	info := GetFuncLookup("number")
	value, err := info.Generate(New(0), &mapData, info)
	if err != nil {
		t.Fatalf("number with min 1.0 and max 1e3 returned an error: %v", err)
	}
	if n := value.(int); n < 1 || n > 1000 {
		t.Fatalf("Expected a number between 1 and 1000 but got %d", n)
	}
}

func TestLookupChecking(t *testing.T) {
	faker := New(0)

	for field, info := range FuncLookups {
		var mapData MapParams
		if len(info.Params) != 0 {
			// Make sure mapdata is set
			if mapData == nil {
				mapData = make(MapParams)
			}

			// Loop through params and add fields to mapdata
			for _, p := range info.Params {
				// If default is empty and has options randomly pick one
				if p.Default == "" && len(p.Options) != 0 {
					mapData[p.Field] = []string{p.Options[rand.IntN(len(p.Options))]}
					continue
				} else if p.Default != "" {
					// If p.Type is []uint, then we need to convert it to []string
					if strings.HasPrefix(p.Type, "[") {
						// Remove [] from type
						defaultClean := p.Default[1 : len(p.Default)-1]
						mapData[p.Field] = strings.Split(defaultClean, ",")
					} else {
						mapData[p.Field] = []string{p.Default}
					}

					continue
				}

				switch p.Type {
				case "bool":
					mapData[p.Field] = []string{fmt.Sprintf("%v", Bool())}
				case "string":
					mapData[p.Field] = []string{Letter()}
				case "uint":
					mapData[p.Field] = []string{fmt.Sprintf("%v", Uint16())}
				case "int":
					mapData[p.Field] = []string{fmt.Sprintf("%v", Int16())}
				case "float":
					mapData[p.Field] = []string{fmt.Sprintf("%v", Float32())}
				case "[]string":
					mapData[p.Field] = []string{Letter(), Letter(), Letter(), Letter()}
				case "[]int":
					mapData[p.Field] = []string{fmt.Sprintf("%d", Int8()), fmt.Sprintf("%d", Int8()), fmt.Sprintf("%d", Int8()), fmt.Sprintf("%d", Int8())}
				case "[]uint":
					mapData[p.Field] = []string{fmt.Sprintf("%d", Uint8()), fmt.Sprintf("%d", Uint8()), fmt.Sprintf("%d", Uint8()), fmt.Sprintf("%d", Uint8())}
				case "[]float":
					mapData[p.Field] = []string{fmt.Sprintf("%v", Float32()), fmt.Sprintf("%v", Float32()), fmt.Sprintf("%v", Float32()), fmt.Sprintf("%v", Float32())}
				case "[]Field":
					mapData[p.Field] = []string{`{"name":"first_name","function":"firstname"}`}
				case "interface":
					mapData[p.Field] = []string{Letter()}
				case "any":
					mapData[p.Field] = []string{Letter()}
				default:
					t.Fatalf("Looking for %s but switch case doesnt have it", p.Type)
				}
			}
		}

		_, err := info.Generate(faker, &mapData, &info)
		if err != nil {
			t.Fatalf("%s failed - Err: %s - Data: %v", field, err, mapData)
		}
	}
}

// Make sure all lookups have specific fields
func TestLookupCheckFields(t *testing.T) {
	for field, info := range FuncLookups {
		if info.Display == "" {
			t.Fatalf("%s is missing a display", field)
		}
		if info.Category == "" {
			t.Fatalf("%s is missing a category", field)
		}
		if info.Example == "" {
			t.Fatalf("%s is missing an example", field)
		}
		if info.Output == "" {
			t.Fatalf("%s is misssing output", field)
		}

		// Check aliases - should be a slice (can be empty but should be initialized)
		if info.Aliases == nil {
			t.Fatalf("%s is missing aliases slice (should be initialized even if empty)", field)
		} else if len(info.Aliases) == 0 {
			t.Fatalf("%s has empty aliases slice", field)
		}

		// Check keywords - should be a slice (can be empty but should be initialized)
		if info.Keywords == nil {
			t.Fatalf("%s is missing keywords slice (should be initialized even if empty)", field)
		} else if len(info.Keywords) == 0 {
			t.Fatalf("%s has empty keywords slice", field)
		}

		// Make sure aliases and keywords dont have the same values in them
		for _, alias := range info.Aliases {
			if slices.Contains(info.Keywords, alias) {
				t.Fatalf("Keywords and Aliases should be unique. Check each field and only use one of the values that best matches the field. %s has duplicate alias %s", field, alias)
			}
		}

		// Make sure keywords dont contain the display name (case-insensitive)
		displayLower := strings.ToLower(info.Display)
		for _, keyword := range info.Keywords {
			if strings.ToLower(keyword) == displayLower {
				t.Fatalf("Keywords should not contain the display name. %s has display name %q which appears in keywords as %q", field, info.Display, keyword)
			}
		}

		// Check params
		if info.Params != nil {
			for _, p := range info.Params {
				if p.Field == "" {
					t.Fatalf("Field %s param %s is missing a field", field, p.Field)
				}
				if p.Display == "" {
					t.Fatalf("Field %s param %s is missing a display", field, p.Field)
				}
				if p.Type == "" {
					t.Fatalf("Field %s param %s is missing a type", field, p.Field)
				}
				if p.Description == "" {
					t.Fatalf("Field %s param %s is missing a description", field, p.Field)
				}
			}
		}
	}
}

func TestLookupSearchHygiene(t *testing.T) {
	stop := map[string]struct{}{
		"a": {}, "an": {}, "the": {}, "of": {}, "for": {}, "to": {}, "and": {},
		"or": {}, "in": {}, "on": {}, "with": {}, "by": {}, "from": {},
	}
	for key, info := range FuncLookups {
		// counts
		if len(info.Aliases) < 3 || len(info.Aliases) > 30 {
			t.Fatalf("%s aliases count should be 3–30 got %d", key, len(info.Aliases))
		}
		if len(info.Keywords) < 6 || len(info.Keywords) > 50 {
			t.Fatalf("%s keywords count should be 6–50 got %d", key, len(info.Keywords))
		}

		// normalization
		seen := map[string]string{}
		norm := func(s string) string {
			s = strings.ToLower(strings.TrimSpace(s))
			s = strings.Map(func(r rune) rune {
				if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == ' ' || r == '-' {
					return r
				}
				return -1
			}, s)
			return strings.Join(strings.Fields(s), " ")
		}

		for _, a := range info.Aliases {
			an := norm(a)
			if an == "" || an != a {
				t.Fatalf("%s alias must be lowercase ascii and trimmed: %q", key, a)
			}
			if _, bad := stop[an]; bad {
				t.Fatalf("%s alias contains stopword: %q", key, a)
			}
			if prev, dup := seen[an]; dup {
				t.Fatalf("%s duplicate alias: %q equals %q", key, a, prev)
			}
			seen[an] = "alias"
		}
		for _, k := range info.Keywords {
			kn := norm(k)
			if kn == "" || kn != k {
				t.Fatalf("%s keyword must be lowercase ascii and trimmed: %q", key, k)
			}
			if strings.Contains(kn, " ") {
				t.Fatalf("%s keyword must be a single token or hyphenated: %q", key, k)
			}
			if _, bad := stop[kn]; bad {
				t.Fatalf("%s keyword contains stopword: %q", key, k)
			}
			if where, clash := seen[kn]; clash {
				t.Fatalf("%s duplicate across %s and keyword: %q", key, where, k)
			}
			seen[kn] = "keyword"
		}
	}
}

func TestLookupRemove(t *testing.T) {
	funcName := "friendname"

	AddFuncLookup(funcName, Info{
		Category:    "custom",
		Description: "Random friend name",
		Example:     "bill",
		Output:      "string",
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return RandomString([]string{"bill", "bob", "sally"}), nil
		},
	})

	info := GetFuncLookup(funcName)
	if info == nil {
		t.Fatal("Could not find lookup")
	}

	RemoveFuncLookup(funcName)

	info = GetFuncLookup(funcName)
	if info != nil {
		t.Fatal("Got info when I shouldn't have")
	}
}

func TestLookupCalls(t *testing.T) {
	faker := New(0)

	for _, info := range FuncLookups {
		mapData := make(MapParams)

		// If parameters are required build it
		if len(info.Params) != 0 {
			// Loop through params and add fields to mapdata
			for _, p := range info.Params {
				// If default is empty and has options randomly pick one
				if p.Default == "" && len(p.Options) != 0 {
					mapData.Add(p.Field, p.Options[faker.IntN(len(p.Options))])
					continue
				} else if p.Default != "" {
					// If p.Type is []uint, then we need to convert it to []string
					if strings.HasPrefix(p.Type, "[") {
						// Remove [] from type
						defaultClean := p.Default[1 : len(p.Default)-1]

						// Split on comma
						defaultSplit := strings.Split(defaultClean, ",")

						// Loop through defaultSplit and add to mapData
						for _, s := range defaultSplit {
							mapData.Add(p.Field, s)
						}
					} else {
						mapData.Add(p.Field, p.Default)
					}

					continue
				}

				switch p.Type {
				case "bool":
					mapData.Add(p.Field, fmt.Sprintf("%v", Bool()))
				case "string":
					mapData.Add(p.Field, Letter())
				case "uint":
					mapData.Add(p.Field, fmt.Sprintf("%v", Uint16()))
				case "int":
					mapData.Add(p.Field, fmt.Sprintf("%v", Int16()))
				case "float":
					mapData.Add(p.Field, fmt.Sprintf("%v", Float32()))
				case "[]string":
					mapData.Add(p.Field, Letter())
					mapData.Add(p.Field, Letter())
					mapData.Add(p.Field, Letter())
					mapData.Add(p.Field, Letter())
				case "[]int":
					mapData.Add(p.Field, fmt.Sprintf("%d", Int8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", Int8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", Int8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", Int8()))
				case "[]uint":
					mapData.Add(p.Field, fmt.Sprintf("%d", Uint8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", Uint8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", Uint8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", Uint8()))
				case "[]float":
					mapData.Add(p.Field, fmt.Sprintf("%v", Float32()))
					mapData.Add(p.Field, fmt.Sprintf("%v", Float32()))
					mapData.Add(p.Field, fmt.Sprintf("%v", Float32()))
					mapData.Add(p.Field, fmt.Sprintf("%v", Float32()))
				case "[]Field":
					mapData.Add(p.Field, `{"name":"first_name","function":"firstname"}`)
				case "any":
					mapData[p.Field] = []string{Letter()}
				default:
					t.Fatalf("Looking for %s but switch case doesnt have it", p.Type)
				}
			}
		}

		_, err := info.Generate(faker, &mapData, &info)
		if err != nil {
			t.Fatal(err)
		}

	}
}

// A param that is optional and has no default can be left out, the function falls back to its own choice
func TestLookupCallsWithoutOptionalParams(t *testing.T) {
	faker := New(0)

	for funcName, info := range FuncLookups {
		for _, optional := range info.Params {
			if !optional.Optional || optional.Default != "" {
				continue
			}

			// Give every other param a value that works and leave this one out
			mapData := NewMapParams()
			for _, p := range info.Params {
				switch {
				case p.Field == optional.Field:
				case p.Default != "":
					for _, value := range paramDefault(&p) {
						mapData.Add(p.Field, value)
					}
				case len(p.Options) != 0:
					mapData.Add(p.Field, p.Options[0])
				case p.Type == "int" || p.Type == "uint":
					mapData.Add(p.Field, "1")
				default:
					mapData.Add(p.Field, "a")
				}
			}

			if _, err := info.Generate(faker, mapData, &info); err != nil {
				t.Errorf("%s fails without the optional param %s: %v", funcName, optional.Field, err)
			}
		}
	}
}

func TestLookupCallsErrorParams(t *testing.T) {
	// Look through lookups and empty defaults values to help with tests
	for funcName, info := range FuncLookups {
		if info.Params != nil || len(info.Params) != 0 {
			params := []Param{}
			for _, p := range info.Params {
				p.Default = ""
				params = append(params, p)
			}
			info.Params = params

			AddFuncLookup(funcName, info)
		}
	}

	// Initiate new faker
	faker := New(0)

	for funcName, info := range FuncLookups {
		// If parameters are not required skip it. We are only testing params
		if len(info.Params) == 0 {
			continue
		}

		// Loop through each param and mark each one fail
		for i := 0; i < len(info.Params); i++ {
			mapData := NewMapParams()
			skip := false
			currentEmptyParam := ""
			currentEmptyType := ""

			// Loop through params and add fields to mapdata
			for ii, p := range info.Params {
				// If the length is equal to the param loop
				// purposly not add that field to trigger an error
				if i == ii {
					currentEmptyParam = p.Field
					currentEmptyType = p.Type

					// If param is optional skip it
					if p.Optional {
						skip = true
					}

					continue
				}

				if p.Default != "" {
					mapData.Add(p.Field, p.Default)
					continue
				}

				switch p.Type {
				case "bool":
					mapData.Add(p.Field, fmt.Sprintf("%v", Bool()))
				case "string":
					mapData.Add(p.Field, Letter())
				case "uint":
					mapData.Add(p.Field, fmt.Sprintf("%v", Uint16()))
				case "int":
					mapData.Add(p.Field, fmt.Sprintf("%v", Int16()))
				case "float":
					mapData.Add(p.Field, fmt.Sprintf("%v", Float32()))
				case "[]string":
					mapData.Add(p.Field, Letter())
					mapData.Add(p.Field, Letter())
					mapData.Add(p.Field, Letter())
					mapData.Add(p.Field, Letter())
				case "[]int":
					mapData.Add(p.Field, fmt.Sprintf("%d", Int8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", Int8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", Int8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", Int8()))
				case "[]uint":
					mapData.Add(p.Field, fmt.Sprintf("%d", Uint8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", Uint8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", Uint8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", Uint8()))
				case "[]float":
					mapData.Add(p.Field, fmt.Sprintf("%v", Float32()))
					mapData.Add(p.Field, fmt.Sprintf("%v", Float32()))
					mapData.Add(p.Field, fmt.Sprintf("%v", Float32()))
					mapData.Add(p.Field, fmt.Sprintf("%v", Float32()))
				case "[]Field":
					mapData.Add(p.Field, `{"name":"first_name","function":"firstname"}`)
				default:
					t.Fatalf("Looking for %s but switch case doesnt have it", p.Type)
				}
			}

			if !skip {
				_, err := info.Generate(faker, mapData, &info)
				if err == nil {
					t.Error(funcName+" should have failed on param", currentEmptyParam)
				}

				// A param without a value (null or []) is not given either, it has to fail
				// the same way and not panic. For a list [] is an empty list, so skip those.
				if !strings.HasPrefix(currentEmptyType, "[") {
					func() {
						defer func() {
							if r := recover(); r != nil {
								t.Errorf("%s panicked on param %s without a value: %v", funcName, currentEmptyParam, r)
							}
						}()

						(*mapData)[currentEmptyParam] = nil
						if _, err := info.Generate(faker, mapData, &info); err == nil {
							t.Error(funcName+" should have failed on param", currentEmptyParam, "without a value")
						}
					}()
				}
			}
		}
	}

	// Reset lookup functions back
	initLookup()
}
