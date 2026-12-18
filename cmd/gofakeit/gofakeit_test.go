package main

import (
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7/data"
)

func TestMain(t *testing.T) {
	rescueStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// add function argument
	os.Args = []string{}
	os.Args = append(os.Args, "gofakeit.go") // Fake filename to more accurately test main
	os.Args = append(os.Args, "lastname")
	main()

	w.Close()
	out, _ := io.ReadAll(r)
	os.Stdout = rescueStdout

	// Get output string
	outStr := string(out)

	// Check if lastname is in the data array
	isIn := false
	// main ends the output with a newline
	for _, v := range data.Person["last"] {
		if v+"\n" == outStr {
			isIn = true
		}
	}

	// If not in array, fail
	if !isIn {
		t.Errorf("lastname %s not in data array", outStr)
	}
}

func TestFunctionLoop(t *testing.T) {
	rescueStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// add function argument and loop
	os.Args = []string{}
	os.Args = append(os.Args, "gofakeit.go") // Fake filename to more accurately test main
	os.Args = append(os.Args, "generate")
	os.Args = append(os.Args, "hello")
	os.Args = append(os.Args, "-loop=5")
	main()

	w.Close()
	out, _ := io.ReadAll(r)
	os.Stdout = rescueStdout

	// Get output string
	outStr := string(out)

	// Check to make sure hello is in the output 5 times
	if strings.Count(outStr, "hello") != 5 {
		t.Errorf("hello not in output 5 times")
	}
}

// runMain runs the command like it is run from the shell and returns what it printed
func runMain(args ...string) string {
	rescueStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	os.Args = append([]string{"gofakeit.go"}, args...) // Fake filename to more accurately test main
	main()

	w.Close()
	out, _ := io.ReadAll(r)
	os.Stdout = rescueStdout

	return string(out)
}

func TestFunctionLoopWithSpace(t *testing.T) {
	// The value of the loop flag can be its own argument
	outStr := runMain("generate", "hello", "-loop", "3")
	if outStr != "hello\nhello\nhello\n" {
		t.Errorf("expected hello 3 times, got %q", outStr)
	}

	outStr = runMain("--loop", "2", "generate", "hello")
	if outStr != "hello\nhello\n" {
		t.Errorf("expected hello 2 times, got %q", outStr)
	}
}

func TestArgumentWithLoopInIt(t *testing.T) {
	// Only a flag is a flag, an argument that has -loop in it is passed to the function
	outStr := runMain("generate", "hello-loop")
	if outStr != "hello-loop\n" {
		t.Errorf("expected hello-loop, got %q", outStr)
	}
}

func TestNegativeNumberArguments(t *testing.T) {
	// A dash before a number is a sign, not a flag
	outStr := runMain("number", "-5", "-1", "-loop=200")
	lines := strings.Split(strings.TrimSuffix(outStr, "\n"), "\n")
	if len(lines) != 200 {
		t.Fatalf("expected 200 lines, got %d", len(lines))
	}
	for _, line := range lines {
		n, err := strconv.Atoi(line)
		if err != nil || n < -5 || n > -1 {
			t.Fatalf("expected a number from -5 to -1, got %q", line)
		}
	}
}

func TestParseArgs(t *testing.T) {
	tests := []struct {
		args    []string
		want    []string
		loop    int
		named   map[string]string
		wantErr bool
	}{
		{args: []string{"name"}, want: []string{"name"}, loop: 1},
		{args: []string{"name", "-loop=3"}, want: []string{"name"}, loop: 3},
		{args: []string{"name", "-loop", "3"}, want: []string{"name"}, loop: 3},
		{args: []string{"name", "--loop=3"}, want: []string{"name"}, loop: 3},
		{args: []string{"--loop", "3", "name"}, want: []string{"name"}, loop: 3},
		{args: []string{"-loop=2", "name"}, want: []string{"name"}, loop: 2},
		{args: []string{"number", "-5", "-1"}, want: []string{"number", "-5", "-1"}, loop: 1},
		{args: []string{"float64range", "-1.5", "2.5", "-loop=4"}, want: []string{"float64range", "-1.5", "2.5"}, loop: 4},
		{args: []string{"randomstring", "a-loop,b"}, want: []string{"randomstring", "a-loop,b"}, loop: 1},
		{args: []string{"name", "-verbose"}, want: []string{"name"}, loop: 1, named: map[string]string{"verbose": ""}},
		{args: []string{"json", "-fields=id:uuid,name:firstname", "--Indent", "-loop=2"}, want: []string{"json"}, loop: 2, named: map[string]string{"fields": "id:uuid,name:firstname", "indent": ""}},
		{args: []string{"csv", `-fields=[{"name":"a=b","function":"uuid"}]`}, want: []string{"csv"}, loop: 1, named: map[string]string{"fields": `[{"name":"a=b","function":"uuid"}]`}},
		{args: []string{"name", "-loop"}, wantErr: true},
		{args: []string{"name", "-loop=x"}, wantErr: true},
		{args: []string{"name", "-loop", "x"}, wantErr: true},
	}

	for _, tt := range tests {
		got, loop, named, err := parseArgs(tt.args)
		if tt.wantErr {
			if err == nil {
				t.Errorf("%q: expected an error", tt.args)
			}
			continue
		}
		if err != nil {
			t.Errorf("%q: unexpected error %v", tt.args, err)
			continue
		}
		if loop != tt.loop || strings.Join(got, "\x00") != strings.Join(tt.want, "\x00") {
			t.Errorf("%q: expected %q and loop %d, got %q and loop %d", tt.args, tt.want, tt.loop, got, loop)
		}
		if len(named) != len(tt.named) || !maps.Equal(named, tt.named) {
			t.Errorf("%q: expected named %v, got %v", tt.args, tt.named, named)
		}
	}
}

func TestNotEnoughArgs(t *testing.T) {
	seed := uint64(11)
	args := []string{}

	_, err := mainFunc(seed, args, 1, nil)
	if !errors.Is(err, errNoFuncRunMsg) {
		t.Error("Expected error, got no error")
	}
}

func TestNoFunction(t *testing.T) {
	seed := uint64(11)
	args := []string{"notafunction"}

	_, err := mainFunc(seed, args, 1, nil)
	if !errors.Is(err, errNoFuncRunMsg) {
		t.Error("Expected error, got no error")
	}
}

func TestFunctionSimple(t *testing.T) {
	seed := uint64(11)
	args := []string{"firstname"}

	outStr, err := mainFunc(seed, args, 1, nil)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Check if lastname is in the data array
	isIn := false
	for _, v := range data.Person["first"] {
		if v == outStr {
			isIn = true
		}
	}

	// If not in array, fail
	if !isIn {
		t.Errorf("firstname %s not in data array", outStr)
	}
}

func TestFunctionWithParams(t *testing.T) {
	strs := []string{"hello", "world", "whats", "up"}

	seed := uint64(11)
	args := []string{"shufflestrings", strings.Join(strs, ",")}

	outStr, err := mainFunc(seed, args, 1, nil)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if outStr != `["up","world","whats","hello"]` {
		t.Errorf("shufflestrings output is not in the right order. Got: %s", outStr)
	}
}

func TestFunctionOutputFormat(t *testing.T) {
	tests := []struct {
		args  []string
		check func(out string) bool
	}{
		// Structs, pointers to structs and maps come out as json, not as Go values or pointer addresses
		{[]string{"person"}, func(out string) bool {
			var p map[string]any
			return json.Unmarshal([]byte(out), &p) == nil && p["first_name"] != nil && p["address"] != nil
		}},
		{[]string{"album"}, func(out string) bool {
			var a map[string]any
			return json.Unmarshal([]byte(out), &a) == nil && a["name"] != nil
		}},
		{[]string{"map"}, func(out string) bool {
			var m map[string]any
			return json.Unmarshal([]byte(out), &m) == nil
		}},
		// Bytes are a finished document and come out as they are
		{[]string{"svg"}, func(out string) bool { return strings.HasPrefix(out, "<svg") }},
		// Times print as RFC3339, like the date function
		{[]string{"pastdate"}, func(out string) bool {
			_, err := time.Parse(time.RFC3339, out)
			return err == nil
		}},
		// Numbers, bools and strings print as they are
		{[]string{"int8"}, func(out string) bool { _, err := strconv.ParseInt(out, 10, 8); return err == nil }},
		{[]string{"bool"}, func(out string) bool { return out == "true" || out == "false" }},
		{[]string{"loremipsumsentence", "3"}, func(out string) bool { return len(strings.Fields(out)) == 3 }},
	}

	for _, tt := range tests {
		out, err := mainFunc(11, tt.args, 1, nil)
		if err != nil {
			t.Errorf("%v: unexpected error %v", tt.args, err)
			continue
		}
		if strings.Contains(out, "&{") || strings.Contains(out, "0x") {
			t.Errorf("%v: output looks like a Go value: %s", tt.args, out)
		}
		if !tt.check(out) {
			t.Errorf("%v: unexpected output: %s", tt.args, out)
		}
	}
}

func TestHelp(t *testing.T) {
	seed := uint64(11)
	args := []string{"help"}

	outStr, err := mainFunc(seed, args, 1, nil)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Make sure outStr contains NAME, SYNOPSIS, DESCRIPTION
	if !strings.Contains(outStr, "NAME") {
		t.Errorf("help output does not contain NAME")
	}
	if !strings.Contains(outStr, "SYNOPSIS") {
		t.Errorf("help output does not contain SYNOPSIS")
	}
	if !strings.Contains(outStr, "DESCRIPTION") {
		t.Errorf("help output does not contain DESCRIPTION")
	}
}

func TestList(t *testing.T) {
	seed := uint64(11)
	args := []string{"list"}

	outStr, err := mainFunc(seed, args, 1, nil)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Make sure outStr contains person, word, address, string, and number
	if !strings.Contains(outStr, "person") {
		t.Errorf("list output does not contain person")
	}
	if !strings.Contains(outStr, "word") {
		t.Errorf("list output does not contain word")
	}
	if !strings.Contains(outStr, "address") {
		t.Errorf("list output does not contain address")
	}
	if !strings.Contains(outStr, "string") {
		t.Errorf("list output does not contain string")
	}
	if !strings.Contains(outStr, "number") {
		t.Errorf("list output does not contain number")
	}
}

func TestListCategory(t *testing.T) {
	seed := uint64(11)
	args := []string{"list", "person"}

	outStr, err := mainFunc(seed, args, 1, nil)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Make sure outStr contains email, firstname, lastname, and gender
	if !strings.Contains(outStr, "email") {
		t.Errorf("list category output does not contain email")
	}
	if !strings.Contains(outStr, "firstname") {
		t.Errorf("list category output does not contain firstname")
	}
	if !strings.Contains(outStr, "lastname") {
		t.Errorf("list category output does not contain lastname")
	}
	if !strings.Contains(outStr, "gender") {
		t.Errorf("list category output does not contain gender")
	}
}

func TestListCategoryFunction(t *testing.T) {
	seed := uint64(11)
	args := []string{"list", "word", "noun"}

	outStr, err := mainFunc(seed, args, 1, nil)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	outStr = strings.ToLower(outStr)

	// Make sure outStr contains random noun
	if !strings.Contains(outStr, "noun") {
		t.Errorf("list category function output does not contain random noun")
	}
}

func TestParseFields(t *testing.T) {
	tests := []struct {
		value   string
		want    []string
		wantErr bool
	}{
		{value: "id:uuid,name:firstname", want: []string{`{"function":"uuid","name":"id"}`, `{"function":"firstname","name":"name"}`}},
		{value: " email , id : autoincrement ,", want: []string{`{"function":"email","name":"email"}`, `{"function":"autoincrement","name":"id"}`}},
		{value: `[{"name":"age","function":"number","params":{"min":"1"}}]`, want: []string{`{"name":"age","function":"number","params":{"min":"1"}}`}},
		{value: `{"name":"id","function":"uuid"}`, want: []string{`{"name":"id","function":"uuid"}`}},
		{value: "", wantErr: true},
		{value: ":uuid", wantErr: true},
		{value: "id:", wantErr: true},
		{value: `[{"name":"id"}]`, wantErr: true},
		{value: `[{"name":"id",`, wantErr: true},
	}

	for _, tt := range tests {
		got, err := parseFields(tt.value)
		if tt.wantErr {
			if err == nil {
				t.Errorf("%q: expected an error, got %q", tt.value, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("%q: unexpected error %v", tt.value, err)
			continue
		}
		if strings.Join(got, "\n") != strings.Join(tt.want, "\n") {
			t.Errorf("%q: expected %q, got %q", tt.value, tt.want, got)
		}
	}
}

func TestFunctionFields(t *testing.T) {
	// Named fields
	out, err := mainFunc(11, []string{"json"}, 1, map[string]string{"fields": "id:autoincrement,name:firstname", "type": "array", "rowcount": "2"})
	if err != nil {
		t.Fatal(err)
	}
	var rows []map[string]any
	if err := json.Unmarshal([]byte(out), &rows); err != nil || len(rows) != 2 || rows[1]["id"] != float64(2) || rows[0]["name"] == "" {
		t.Fatalf("json: unexpected output %s (%v)", out, err)
	}

	// Fields given in order, the last param of csv
	out, err = mainFunc(11, []string{"csv", ";", "3", "id:autoincrement,name:firstname"}, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 4 || lines[0] != "id;name" || !strings.HasPrefix(lines[3], "3;") {
		t.Fatalf("csv: unexpected output %q", out)
	}

	// A named param replaces the one given in order, and a bool flag without a value is true
	out, err = mainFunc(11, []string{"xml", "array", "x", "r", "5"}, 1, map[string]string{"rowcount": "1", "indent": "", "fields": `[{"name":"n","function":"number","params":{"min":"7","max":"7"}}]`})
	if err != nil {
		t.Fatal(err)
	}
	if out != "<x>\n    <r>\n        <n>7</n>\n    </r>\n</x>" {
		t.Fatalf("xml: unexpected output %q", out)
	}

	// Flags that are not params of the function are ignored
	if _, err = mainFunc(11, []string{"firstname"}, 1, map[string]string{"verbose": ""}); err != nil {
		t.Fatal(err)
	}
}

func TestFunctionParamErrors(t *testing.T) {
	tests := []struct {
		args  []string
		named map[string]string
		want  string
	}{
		{[]string{"json"}, nil, "json needs fields, like -fields=id:uuid,name:firstname"},
		{[]string{"sql"}, map[string]string{"fields": "id:uuid"}, "sql needs table, like -table=value"},
		{[]string{"csv"}, map[string]string{"rowcount": ""}, "-rowcount needs a value, like -rowcount=100"},
		{[]string{"csv"}, map[string]string{"fields": "id:"}, `fields: field "id:" needs a name and a function`},
		{[]string{"csv"}, map[string]string{"fields": "id:nope"}, "invalid function, nope does not exist"},
	}

	for _, tt := range tests {
		_, err := mainFunc(11, tt.args, 1, tt.named)
		if err == nil || !strings.HasPrefix(err.Error(), tt.want) {
			t.Errorf("%v %v: expected error %q, got %v", tt.args, tt.named, tt.want, err)
		}
	}
}

func TestMainNewline(t *testing.T) {
	// Text ends with one newline, csv already ends with one
	if out := runMain("csv", "-fields=id:autoincrement", "-rowcount=1"); out != "id\n1\n" {
		t.Errorf("csv: expected one newline at the end, got %q", out)
	}

	// Binary output is written as it was generated
	out := runMain("imagepng", "11", "11")
	if !strings.HasPrefix(out, "\x89PNG") || !strings.HasSuffix(out, "IEND\xaeB`\x82") {
		t.Errorf("imagepng: the png was changed, it ends with %q", out[max(0, len(out)-8):])
	}
}
