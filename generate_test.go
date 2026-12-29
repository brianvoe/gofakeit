package gofakeit

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestGenerate(t *testing.T) {
	output := ""
	var err error

	numTests := 1000
	for range numTests {
		output, err = Generate("{firstname} {lastname} {email} #?#?#?")
		if err != nil {
			t.Error(err)
		}
		if strings.Contains(output, "{") || strings.Contains(output, "}") {
			t.Error("Output should not contain either { or }. Output: ", output)
		}
	}
}

func TestGenerate_Sub(t *testing.T) {
	t.Run("Simple", func(t *testing.T) {
		Seed(11)

		output, err := Generate("{randomstring:[{firstname},{lastname}]}")
		if err != nil {
			t.Error(err)
		}
		if output == "" {
			t.Error("Output was empty")
		}
	})

	t.Run("Complex", func(t *testing.T) {
		Seed(11)

		output, err := Generate("{randomstring:[{randomstring:[{firstname},{lastname}]},{randomstring:[{firstname},{lastname}]}]}")
		if err != nil {
			t.Error(err)
		}
		if output == "" {
			t.Error("Output was empty")
		}
	})
}

func ExampleGenerate() {
	Seed(11)

	genStr, _ := Generate("{firstname} {lastname} {email} #?#?#?")
	fmt.Println(genStr)
	genStr, _ = Generate("{sentence}")
	fmt.Println(genStr)
	genStr, _ = Generate("{shuffleints:[1,2,3]}")
	fmt.Println(genStr)
	genStr, _ = Generate("{randomint:[1,2,3,-4]}")
	fmt.Println(genStr)
	genStr, _ = Generate("{randomuint:[1,2,3,4]}")
	fmt.Println(genStr)
	genStr, _ = Generate("{number:1,50}")
	fmt.Println(genStr)
	genStr, _ = Generate("{shufflestrings:[key:value,int:string,1:2,a:b]}")
	fmt.Println(genStr)

	// Output: Laurel McClure sethsoto45@wallace.com 8K8b1M
	// Retire outdated problem each quarter.
	// [2 3 1]
	// 2
	// 4
	// 16
	// [int:string key:value a:b 1:2]
}

func ExampleFaker_Generate() {
	f := New(11)

	genStr, _ := f.Generate("{firstname} {lastname} {email} #?#?#?")
	fmt.Println(genStr)
	genStr, _ = f.Generate("{sentence}")
	fmt.Println(genStr)
	genStr, _ = f.Generate("{shuffleints:[1,2,3]}")
	fmt.Println(genStr)
	genStr, _ = f.Generate("{randomint:[1,2,3,-4]}")
	fmt.Println(genStr)
	genStr, _ = f.Generate("{randomuint:[1,2,3,4]}")
	fmt.Println(genStr)
	genStr, _ = f.Generate("{number:1,50}")
	fmt.Println(genStr)
	genStr, _ = f.Generate("{shufflestrings:[key:value,int:string,1:2,a:b]}")
	fmt.Println(genStr)

	// Output: Laurel McClure sethsoto45@wallace.com 8K8b1M
	// Retire outdated problem each quarter.
	// [2 3 1]
	// 2
	// 4
	// 16
	// [int:string key:value a:b 1:2]
}

func BenchmarkGenerate(b *testing.B) {
	f := New(0)

	b.Run("simple_single_function", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			generate(f, "{firstname}")
		}
	})

	b.Run("simple_multiple_functions", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			generate(f, "{firstname} {lastname} {email}")
		}
	})

	b.Run("function_with_params", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			generate(f, "{number:1,100}")
		}
	})

	b.Run("multiple_functions_with_params", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			generate(f, "{number:1,100} {sentence} {color}")
		}
	})

	b.Run("mixed_letters_numbers", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			generate(f, "###-???-###")
		}
	})

	b.Run("complex_mixed", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			generate(f, "{firstname} {lastname} - {email} - ID: ###-???-### - {number:1,1000}")
		}
	})

	b.Run("no_replacements", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			generate(f, "just a plain string with no replacements")
		}
	})

	b.Run("many_functions", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			generate(f, "{firstname} {lastname} {email} {phone} {address} {city} {state} {zip} {country}")
		}
	})

	b.Run("nested_params", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			generate(f, "{randomstring:[hello,world,foo,bar]}")
		}
	})

	b.Run("nested_complex", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			generate(f, "{randomstring:[{randomstring:[{firstname},{lastname}]},{randomstring:[{firstname},{lastname}]}]}")
		}
	})

	b.Run("bio_template", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			generate(f, "A {jobtitle} who {verb} {noun} and practices {hobby} in {city}.")
		}
	})

	b.Run("sentence_template", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			generate(f, "Choose {adjectivedescriptive} defaults.")
		}
	})

	b.Run("long_string_many_replacements", func(b *testing.B) {
		template := "{firstname} {lastname} lives in {city}, {state} {zip}. Email: {email}, Phone: {phone}. Works as {jobtitle} at {company}. Favorite color: {color}, Animal: {animal}."
		for i := 0; i < b.N; i++ {
			generate(f, template)
		}
	})
}

// FuzzGenerate: random `{...}` templates must not panic; errors are OK.
func FuzzGenerate(f *testing.F) {
	seeds := []string{
		"",
		"plain",
		"{firstname}",
		"{email}",
		"{firstname} {lastname}",
		"{unknown}",
		"{firstname",
		"firstname}",
		"{}",
		"{shufflestrings:[hello,world]}",
		"{randomstring:[{firstname},{lastname}]}",
		"#?#-{email}-{number:1,10}",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, template string) {
		const maxLen = 1 << 12
		if len(template) > maxLen {
			template = template[:maxLen]
		}

		fk := New(0)
		_, err := fk.Generate(template)
		_ = err
	})
}

// Test generate function with various edge cases
func TestGenerateEdgeCases(t *testing.T) {
	testCases := []struct {
		template string
		validate func(string) bool
	}{
		{"{firstname}", func(s string) bool { return len(s) > 0 && !strings.Contains(s, "{") }},
		{"{firstname} {lastname}", func(s string) bool { return len(strings.Fields(s)) >= 2 && !strings.Contains(s, "{") }},
		{"{firstname} {lastname} {email}", func(s string) bool { return strings.Contains(s, "@") && !strings.Contains(s, "{") }},
		{"{number:1,100}", func(s string) bool { return len(s) > 0 && !strings.Contains(s, "{") }},
		{"###-???-###", func(s string) bool { return len(s) == 11 && s[3] == '-' && s[7] == '-' }},
		{"just a plain string", func(s string) bool { return s == "just a plain string" }},
		{"{randomstring:[hello,world]}", func(s string) bool { return s == "hello" || s == "world" }},
		{"A {jobtitle} in {city}.", func(s string) bool {
			return strings.HasPrefix(s, "A ") && strings.HasSuffix(s, ".") && !strings.Contains(s, "{")
		}},
		// Edge cases
		{"{unknown}", func(s string) bool { return s == "{unknown}" }},
		{"{firstname", func(s string) bool { return s == "{firstname" }},
		{"firstname}", func(s string) bool { return s == "firstname}" }},
		{"{}", func(s string) bool { return s == "{}" }},
	}

	for _, tc := range testCases {
		// Test multiple times with different seeds
		for seed := range uint64(10) {
			f := New(seed)
			result, err := generate(f, tc.template)

			if err != nil {
				t.Errorf("Unexpected error for %q (seed %d): %v", tc.template, seed, err)
				continue
			}

			if !tc.validate(result) {
				t.Errorf("Validation failed for %q (seed %d): got %q", tc.template, seed, result)
			}
		}
	}
}

func ExampleFixedWidth() {
	Seed(11)

	value, err := FixedWidth(&FixedWidthOptions{
		RowCount: 3,
		Fields: []Field{
			{Name: "Name", Function: "{firstname} {lastname}"},
			{Name: "Email", Function: "email"},
			{Name: "Password", Function: "password", Params: MapParams{"special": {"false"}}},
			{Name: "Age", Function: "{number:1,100}"},
		},
	})
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(string(value))

	// Output: Name                   Email                         Password         Age
	// Priscilla Thornton     laurelm@wiley.org             L43ypotV1YDf     12
	// Brooke Duncan          amaliarutherford@webb.io      8el82D1ITy54     42
	// Gregg Ford             daija_jordan@jacobson.org     aSZ4zxUD68BQ     8
}

func ExampleFixedWidth_default() {
	Seed(11)

	value, err := FixedWidth(nil)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(string(value))

	// Output: Name                  Email                          Password
	// Nannie Duncan         lgraves@sandoval.io            1SNllwT1q48D
	// Brooklyn Maxwell      abner.morgan@armstrong.io      WIDb9916K89Q
	// Carmen Romero         beau_barker@elliott.net        eiA96ipiszlz
	// Hailie Wiley          sethking@black.name            Wihnxm3xH5DI
	// Marion Wallace        april_muller@joseph.net        3s68UYM9Z0jd
	// Amalia Rutherford     ritabarton@paul.biz            CSi57aHEevd7
	// Roxane Webb           jelliott@nelson.org            4fQ7g89ln4Ht
	// Randy Hamilton        sadie_harrison@vasquez.org     roG6U7HNgvcz
	// Elliott Jacobson      mgleason@brooks.biz            NEDfHa2s5Xcu
}

func ExampleFixedWidth_noHeader() {
	Seed(11)

	value, err := FixedWidth(&FixedWidthOptions{
		RowCount: 3,
		Fields: []Field{
			{Name: "", Function: "{firstname} {lastname}"},
			{Name: "", Function: "email"},
			{Name: "", Function: "password", Params: MapParams{"special": {"false"}}},
			{Name: "", Function: "{number:1,100}"},
		},
	})
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(value)

	// Output: Priscilla Thornton     laurelm@wiley.org             L43ypotV1YDf     12
	// Brooke Duncan          amaliarutherford@webb.io      8el82D1ITy54     42
	// Gregg Ford             daija_jordan@jacobson.org     aSZ4zxUD68BQ     8
}

func ExampleFaker_FixedWidth() {
	f := New(11)

	value, err := f.FixedWidth(&FixedWidthOptions{
		RowCount: 3,
		Fields: []Field{
			{Name: "Name", Function: "{firstname} {lastname}"},
			{Name: "Email", Function: "email"},
			{Name: "Password", Function: "password", Params: MapParams{"special": {"false"}}},
			{Name: "Age", Function: "{number:1,100}"},
		},
	})
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(string(value))

	// Output: Name                   Email                         Password         Age
	// Priscilla Thornton     laurelm@wiley.org             L43ypotV1YDf     12
	// Brooke Duncan          amaliarutherford@webb.io      8el82D1ITy54     42
	// Gregg Ford             daija_jordan@jacobson.org     aSZ4zxUD68BQ     8
}

func TestFixedWidthLookup(t *testing.T) {
	faker := New(0)

	info := GetFuncLookup("fixed_width")

	m := MapParams{
		"rowcount": {"10"},
		"fields": {
			`{"name":"Name","function":"{firstname} {lastname}"}`,
			`{"name":"Email","function":"email"}`,
			`{"name":"Password","function":"password","params":{"special":["false"],"length":["20"]}}`,
			`{"name":"Age","function":"{number:1,100}"}`,
		},
	}

	output, err := info.Generate(faker, &m, info)
	if err != nil {
		t.Fatal(err.Error())
	}

	value := string(output.(string))

	// Check the rumber of rows by counting the newlines, end of file has no newline
	if strings.Count(value, "\n") != 10 {
		t.Error("Expected 10+1(header row footer) rows, got", strings.Count(value, "\n"))
	}

}

func TestFixedWidthNoOptions(t *testing.T) {
	Seed(11)

	_, err := FixedWidth(nil)

	if err != nil {
		t.Fatal(err.Error())
	}

}

// A time used to be written as json, with quotes around it, like "2026-12-20T10:37:45.243477-06:00"
func TestFixedWidthTime(t *testing.T) {
	for _, fn := range []string{"pastdate", "futuredate"} {
		got, err := New(11).FixedWidth(&FixedWidthOptions{RowCount: 1, Fields: []Field{{Name: "t", Function: fn}}})
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(got, "\n")
		if len(lines) != 2 {
			t.Fatalf("%s: expected a header and one row, got %q", fn, got)
		}
		if _, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(lines[1])); err != nil {
			t.Errorf("%s: %v", fn, err)
		}
	}
}

// The job, address, contact and credit card of a person used to be written as memory addresses
func TestGenerateStruct(t *testing.T) {
	for _, function := range []string{"person", "creditcard"} {
		value, err := New(11).Generate("{" + function + "}")
		if err != nil {
			t.Fatal(err)
		}
		if !json.Valid([]byte(value)) {
			t.Errorf("%s is not json: %s", function, value)
		}

		again, err := New(11).Generate("{" + function + "}")
		if err != nil {
			t.Fatal(err)
		}
		if value != again {
			t.Errorf("%s with the same seed is different: %s and %s", function, value, again)
		}
	}

	// An error is still its message
	value, err := New(11).Generate("{error}")
	if err != nil {
		t.Fatal(err)
	}
	if want := New(11).Error().Error(); value != want {
		t.Errorf("got %q, want %q", value, want)
	}
}

// A struct used to be written with the go syntax, like &{Visa 4111111111111111 02/27 123}
func TestFixedWidthStruct(t *testing.T) {
	fields := []Field{{Name: "a", Function: "creditcard"}, {Name: "b", Function: "person"}}

	got, err := New(11).FixedWidth(&FixedWidthOptions{RowCount: 1, Fields: fields})
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(got, "\n")
	if len(lines) != 2 {
		t.Fatalf("expected a header and one row, got %q", got)
	}

	var card CreditCardInfo
	var person PersonInfo
	dec := json.NewDecoder(strings.NewReader(lines[1]))
	if err := dec.Decode(&card); err != nil {
		t.Fatalf("creditcard: %v in %q", err, lines[1])
	}
	if err := dec.Decode(&person); err != nil {
		t.Fatalf("person: %v in %q", err, lines[1])
	}

	f := New(11)
	if want := f.CreditCard(); card != *want {
		t.Errorf("creditcard: got %+v, want %+v", card, *want)
	}
	if want := f.Person(); !reflect.DeepEqual(&person, want) {
		t.Errorf("person: got %+v, want %+v", person, *want)
	}
}

func TestFixedWidthPadding(t *testing.T) {
	got, err := New(11).FixedWidth(&FixedWidthOptions{
		RowCount: 2,
		Fields: []Field{
			{Name: "Name", Function: "Zoë"},
			{Name: "City", Function: "Oslo"},
			{Name: "Note", Function: "  "},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "Name     City     Note\nZoë      Oslo\nZoë      Oslo"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFixedWidthAutoincrement(t *testing.T) {
	got, err := New(11).FixedWidth(&FixedWidthOptions{
		RowCount: 3,
		Fields:   []Field{{Name: "id", Function: "autoincrement"}, {Name: "unit", Function: "Oslo"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := "id     unit\n1      Oslo\n2      Oslo\n3      Oslo"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFixedWidthKeepsOptions(t *testing.T) {
	// The random row count and fields used to be written into the options, so the next call reused them
	options := FixedWidthOptions{}
	if _, err := New(11).FixedWidth(&options); err != nil {
		t.Fatal(err)
	}
	if options.RowCount != 0 || options.Fields != nil {
		t.Errorf("FixedWidth modified options: got %+v", options)
	}
}

func BenchmarkFixedWidthAddresses(b *testing.B) {
	f := New(11)
	options := &FixedWidthOptions{
		RowCount: 1000,
		Fields: []Field{
			{Name: "First", Function: "firstname"},
			{Name: "Last", Function: "lastname"},
			{Name: "City", Function: "city"},
			{Name: "State", Function: "stateabr"},
			{Name: "Zip", Function: "zip"},
		},
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := f.FixedWidth(options); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFixedWidthLookup100(b *testing.B) {
	faker := New(0)

	for i := 0; i < b.N; i++ {
		info := GetFuncLookup("fixed_width")
		m := MapParams{
			"rowcount": {"100"},
			"fields": {
				// `{"name":"Name","function":"{firstname} {lastname}"}`,
				`{"name":"Email","function":"email"}`,
				`{"name":"Password","function":"password","params":{"special":["false"],"length":["20"]}}`,
				`{"name":"Age","function":"{number:1,100}"}`,
			},
		}
		_, err := info.Generate(faker, &m, info)
		if err != nil {
			// Stack trace

			b.Fatal(err.Error())
		}
	}
}

func ExampleRegex() {
	Seed(11)

	fmt.Println(Regex("[abcdef]{5}"))
	fmt.Println(Regex("[[:upper:]]{5}"))
	fmt.Println(Regex("(hello|world|whats|up)"))
	fmt.Println(Regex(`^[a-z]{5,10}@[a-z]{5,10}\.(com|net|org)$`))

	// Output: ffbbd
	// GSNYV
	// up
	// tyyxi@kshtyia.net
}

func ExampleFaker_Regex() {
	f := New(11)

	fmt.Println(f.Regex("[abcdef]{5}"))
	fmt.Println(f.Regex("[[:upper:]]{5}"))
	fmt.Println(f.Regex("(hello|world|whats|up)"))
	fmt.Println(f.Regex(`^[a-z]{5,10}@[a-z]{5,10}\.(com|net|org)$`))

	// Output: ffbbd
	// GSNYV
	// up
	// tyyxi@kshtyia.net
}

var regexes = []struct{ test string }{
	{`^\d+$`},
	{`\D{3}`},
	{`Z{2,5}`},
	{`[^1]{3,5}`},
	{`(ab|bc)def`},
	{`((123)?){3}`},
	{`[^abcdef]{5}`},
	{`[a-zA-Z]{100}`},
	{`[[:upper:]]{5}`},
	{`[^0-5a-z\s]{5}`},
	{`123[0-2]+.*\w{3}`},
	{`(hello|world|whats|up)`},
	{`^\d{1,2}[/](1[0-2]|[1-9])[/]((19|20)\d{2})$`},
	{`^((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])$`},
	{"^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$"},
}

func TestRegex(t *testing.T) {
	for _, r := range regexes {
		for range 100 {
			// Try to compile regexTest
			regCompile, err := regexp.Compile(r.test)
			if err != nil {
				t.Fatal("Error compiling. regex: ", r.test, " failed to compile:", err)
			}

			// Generate string and test it matches the regex syntax
			reg := Regex(r.test)
			if !regCompile.MatchString(reg) {
				t.Error("Generated data does not match regex. Regex: ", r.test, " output: ", reg)
			}
		}
	}
}

func TestRegexNonASCIIClass(t *testing.T) {
	f := New(11)
	for _, pattern := range []string{
		`[^[:ascii:]]{1000}`,
		`[\x{10000}-\x{10FFFF}]{1000}`,
		`[\x{D7FF}-\x{E000}]{8}`, // Only the two endpoints are valid runes.
	} {
		re := regexp.MustCompile("^(?:" + pattern + ")$")
		if got := f.Regex(pattern); !re.MatchString(got) {
			t.Errorf("%s gave %.60q, which does not match", pattern, got)
		}
	}

	// With no match in allStr the generator used to pick the first rune every time.
	if got := f.Regex(`[^[:ascii:]]{8}`); got == strings.Repeat("\u0080", 8) {
		t.Errorf("got the first rune of the class eight times: %q", got)
	}
}

func TestRegexLongRepeat(t *testing.T) {
	for _, pattern := range []string{`a{1000}`, `\d{1000}`, `x{700}$`, `^[a-z]{999}$`, `(ab){500}`, `[^0-9]{600}`, `\w{900}!`} {
		compiled := regexp.MustCompile("^(?:" + pattern + ")$")
		for i := 0; i < 10; i++ {
			if got := Regex(pattern); !compiled.MatchString(got) {
				t.Errorf("Generated data does not match regex. Regex: %s output: %.60q (length %d)", pattern, got, len(got))
			}
		}
	}
}

type panicSource struct{}

func (panicSource) Uint64() uint64 { panic("source gave up") }

// A panic while generating gives the message of the panic, not a dump of the faker
func TestRegexPanic(t *testing.T) {
	if got := NewFaker(panicSource{}, false).Regex(`[a-z]{5}`); got != "source gave up" {
		t.Errorf("Regex gave %q after a panic, want the message of the panic", got)
	}
}

// The number of repeats of * (0 to 10) and + (1 to 10) is drawn once, it used to be drawn again on each pass of the loop,
// so 8 or more repeats were rare
func TestRegexRepeatCounts(t *testing.T) {
	f := New(11)

	for _, tc := range []struct {
		pattern string
		min     int
	}{{`a*`, 0}, {`a+`, 1}} {
		var lengths []int
		for range 20000 {
			lengths = append(lengths, len(f.Regex(tc.pattern)))
		}
		checkUniformCounts(t, tc.pattern, tc.min, 10, lengths)
	}
}

// Every count of {n,m} is possible, an upper bound above 10 used to be ignored: {15,20} always gave 15.
// {n,} repeats up to 10 more times, it used to give n every time
func TestRegexRepeatRange(t *testing.T) {
	f := New(11)

	for _, tc := range []struct {
		pattern  string
		min, max int
	}{
		{`a{2,5}`, 2, 5},
		{`a{7,14}`, 7, 14},
		{`a{15,20}`, 15, 20},
		{`a{0,30}`, 0, 30},
		{`a{2,}`, 2, 12},
		{`a{12,}`, 12, 22},
		{`a{12}`, 12, 12},
	} {
		var lengths []int
		for range 20000 {
			lengths = append(lengths, len(f.Regex(tc.pattern)))
		}
		checkUniformCounts(t, tc.pattern, tc.min, tc.max, lengths)
	}
}

// Nested repeats can ask for far more than the length limit (10 repeats on each level), the output has to stay
// a match instead of returning the "Length limit reached" message
func TestRegexNestedRepeats(t *testing.T) {
	f := New(11)

	for _, pattern := range []string{
		`(((a+)+)+)+`,
		`((((a*)*)*)*)*`,
		`((((ab)+c)+d)+e)+f`,
		`(((a+)+)+)+b{5}c`,
		`(((x*)*)*|((y+)+)+)+z`,
		`((a+){3,5}){4}`,
		`(((é+)+)+)+`,
		`((((\w+\s)+)+)+)+\d{3}`,
	} {
		re := regexp.MustCompile(`^` + pattern + `$`)
		for range 1000 {
			if got := f.Regex(pattern); !re.MatchString(got) {
				t.Fatalf("%s gave %.80q, which does not match", pattern, got)
			}
		}
	}
}

// An alternation keeps every choice that fits in the length limit. The room a choice needs used to be
// counted as 4 bytes for each character, so [0-9]{500} (500 bytes) was dropped from X|[0-9]{500} (#444)
func TestRegexAlternateFits(t *testing.T) {
	f := New(11)

	for _, tc := range []struct {
		pattern string
		long    bool // whether the long choice fits in the limit
	}{
		// The limit is 100 bytes for each byte of the pattern
		{`X|[0-9]{500}`, true},      // limit 1200, 500 bytes
		{`X|[^0-9]{500}`, true},     // limit 1300, picked from allStr so 500 bytes
		{`X|é{300}`, true},          // limit 900, 600 bytes
		{`X|é{500}`, false},         // limit 900, 1000 bytes
		{`X|\x{10000}{300}`, true},  // limit 1600, 1200 bytes
		{`X|\x{10000}{500}`, false}, // limit 1600, 2000 bytes
	} {
		re := regexp.MustCompile(`^(?:` + tc.pattern + `)$`)
		long := 0
		for range 200 {
			got := f.Regex(tc.pattern)
			if !re.MatchString(got) {
				t.Fatalf("%s gave %.60q, which does not match", tc.pattern, got)
			}
			if got != "X" {
				long++
			}
		}
		if tc.long && long == 0 {
			t.Errorf("%s never picked the long choice, it fits in the limit", tc.pattern)
		}
		if !tc.long && long != 0 {
			t.Errorf("%s picked the long choice %d times, it does not fit in the limit", tc.pattern, long)
		}
	}
}

// A template without a regex has nothing to put back, so only the replaced string is allocated
func TestGeneratePlaceholderAllocs(t *testing.T) {
	f := New(11)
	if got := testing.AllocsPerRun(100, func() { _, _ = f.Generate("###-###-####") }); got != 1 {
		t.Errorf("got %v allocs, want 1", got)
	}
}

func TestGenerate_RegexKeepsPlaceholders(t *testing.T) {
	f := New(11)

	for template, pattern := range map[string]string{
		"{regex:colou?r}":                 `^colou?r$`,
		"{regex:#[0-9a-f]{6}}":            `^#[0-9a-f]{6}$`,
		"{regex:(?:ab|cd)#?}":             `^(ab|cd)#?$`,
		"##-{regex:a?b#}-??":              `^\d\d-a?b#-[a-zA-Z]{2}$`,
		"{regex:x?}{regex:y?}":            `^x?y?$`,
		"{generate:{regex:colou?r} ## ?}": `^colou?r \d\d [a-zA-Z]$`,
		"{nope:#?}":                       `^\{nope:\d[a-zA-Z]\}$`,
	} {
		for i := 0; i < 100; i++ {
			got, err := f.Generate(template)
			if err != nil {
				t.Fatalf("%s: %v", template, err)
			}
			if !regexp.MustCompile(pattern).MatchString(got) {
				t.Fatalf("%s generated %q, it should match %s", template, got, pattern)
			}
		}
	}
}

func TestRegex_Struct(t *testing.T) {
	Seed(11)

	type Reggy struct {
		Str1  string `fake:"{regex:^\\d+$}"`
		Str2  string `fake:"{regex:\\D{3}}"`
		Str3  string `fake:"{regex:Z{2,5}}"`
		Str4  string `fake:"{regex:[^1]{3,5}}"`
		Str5  string `fake:"{regex:(ab|bc)def}"`
		Str6  string `fake:"{regex:((123)?){3}}"`
		Str7  string `fake:"{regex:[^abcdef]{5}}"`
		Str8  string `fake:"{regex:[a-zA-Z]{10}}"`
		Str9  string `fake:"{regex:[[:upper:]]{5}}"`
		Str10 string `fake:"{regex:[^0-5a-z\\s]{5}}"`
		Str11 string `fake:"{regex:123[0-2]+.*\\w{3}}"`
		Str12 string `fake:"{regex:(hello|world|whats|up)}"`
		Str13 string `fake:"{regex:^\\d{1,2}[/](1[0-2]|[1-9])[/]((19|20)\\d{2})$}"`
	}

	rg := Reggy{}
	Struct(&rg)

	// Test Str1 matches regex
	if !regexp.MustCompile(`^\d+$`).MatchString(rg.Str1) {
		t.Errorf("Str1 should match regex: ^\\d+$ got: %s", rg.Str1)
	}
	if !regexp.MustCompile(`\D{3}`).MatchString(rg.Str2) {
		t.Errorf("Str2 should match regex: \\D{3} got: %s", rg.Str2)
	}
	if !regexp.MustCompile(`Z{2,5}`).MatchString(rg.Str3) {
		t.Errorf("Str3 should match regex: Z{2,5} got: %s", rg.Str3)
	}
	if !regexp.MustCompile(`[^1]{3,5}`).MatchString(rg.Str4) {
		t.Errorf("Str4 should match regex: [^1]{3,5} got: %s", rg.Str4)
	}
	if !regexp.MustCompile(`(ab|bc)def`).MatchString(rg.Str5) {
		t.Errorf("Str5 should match regex: (ab|bc)def got: %s", rg.Str5)
	}
	if !regexp.MustCompile(`((123)?){3}`).MatchString(rg.Str6) {
		t.Errorf("Str6 should match regex: ((123)?){3} got: %s", rg.Str6)
	}
	if !regexp.MustCompile(`[^abcdef]{5}`).MatchString(rg.Str7) {
		t.Errorf("Str7 should match regex: [^abcdef]{5} got: %s", rg.Str7)
	}
	if !regexp.MustCompile(`[a-zA-Z]{10}`).MatchString(rg.Str8) {
		t.Errorf("Str8 should match regex: [a-zA-Z]{10} got: %s", rg.Str8)
	}
	if !regexp.MustCompile(`[[:upper:]]{5}`).MatchString(rg.Str9) {
		t.Errorf("Str9 should match regex: [[:upper:]]{5} got: %s", rg.Str9)
	}
	if !regexp.MustCompile(`[^0-5a-z\s]{5}`).MatchString(rg.Str10) {
		t.Errorf("Str10 should match regex: [^0-5a-z\\s]{5} got: %s", rg.Str10)
	}
	if !regexp.MustCompile(`123[0-2]+.*\w{3}`).MatchString(rg.Str11) {
		t.Errorf("Str11 should match regex: 123[0-2]+.*\\w{3} got: %s", rg.Str11)
	}
	if !regexp.MustCompile(`(hello|world|whats|up)`).MatchString(rg.Str12) {
		t.Errorf("Str12 should match regex: (hello|world|whats|up) got: %s", rg.Str12)
	}
	if !regexp.MustCompile(`^\d{1,2}[/](1[0-2]|[1-9])[/]((19|20)\d{2})$`).MatchString(rg.Str13) {
		t.Errorf("Str13 should match regex: ^\\d{1,2}[/](1[0-2]|[1-9])[/]((19|20)\\d{2})$ got: %s", rg.Str13)
	}
}

func BenchmarkRegex(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Regex(`(hello|world|whats|up`)
	}
}

func BenchmarkRegexEmail(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Regex("^[a-zA-Z0-9.!#$%&'*+/=?^_`{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$")
	}
}

// FuzzRegex: random RE2 patterns must not panic Regex().
func FuzzRegex(f *testing.F) {
	for _, s := range []string{
		"",
		`a`,
		`[a-z]+`,
		`(hello|world)`,
		`(^)$`,
	} {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, pattern string) {
		const maxLen = 512
		if len(pattern) > maxLen {
			pattern = pattern[:maxLen]
		}
		_ = New(0).Regex(pattern)
	})
}

func ExampleMap() {
	Seed(11)
	fmt.Println(Map())

	// Output: map[cackle:557305.94 galaxy:heels occur:map[fight:[shall cut lastly that someone additionally ambulance could a tennis]] school:930252.94 these:map[frequently:2314010] tour:[fire anyone sometimes that leap whom troop now scarcely since] under:map[huh:[think beyond pack positively were yours]]]
}

func ExampleFaker_Map() {
	f := New(11)
	fmt.Println(f.Map())

	// Output: map[cackle:557305.94 galaxy:heels occur:map[fight:[shall cut lastly that someone additionally ambulance could a tennis]] school:930252.94 these:map[frequently:2314010] tour:[fire anyone sometimes that leap whom troop now scarcely since] under:map[huh:[think beyond pack positively were yours]]]
}

func TestMap(t *testing.T) {
	for range 100 {
		Map()
	}
}

// The number of entries (3 to 10) is drawn once, it used to be drawn again on each pass of the loop,
// so 8 or more entries were rare (7% of the maps, 37% is right, a few less when a key repeats)
func TestMapEntries(t *testing.T) {
	f := New(11)

	big := 0
	for range 2000 {
		if len(f.Map()) >= 8 {
			big++
		}
	}
	if big < 500 {
		t.Errorf("%d of 2000 maps have 8 or more entries, want about 700", big)
	}
}

func BenchmarkMap(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Map()
	}
}
