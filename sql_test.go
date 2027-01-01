package gofakeit

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func ExampleSQL() {
	Seed(11)

	res, _ := SQL(&SQLOptions{
		Table: "people",
		Count: 2,
		Fields: []Field{
			{Name: "id", Function: "autoincrement"},
			{Name: "first_name", Function: "firstname"},
			{Name: "price", Function: "price"},
			{Name: "age", Function: "number", Params: MapParams{"min": {"1"}, "max": {"99"}}},
			{Name: "created_at", Function: "date", Params: MapParams{"format": {"2006-01-02 15:04:05"}}},
		},
	})

	fmt.Println(string(res))

	// Output: INSERT INTO people (id, first_name, price, age, created_at) VALUES (1, 'Priscilla', 985.96, 20, '2023-07-08 17:32:57'),(2, 'Ramon', 639.32, 74, '1996-12-29 07:25:24');
}

func ExampleFaker_SQL() {
	f := New(11)

	res, _ := f.SQL(&SQLOptions{
		Table: "people",
		Count: 2,
		Fields: []Field{
			{Name: "id", Function: "autoincrement"},
			{Name: "first_name", Function: "firstname"},
			{Name: "price", Function: "price"},
			{Name: "age", Function: "number", Params: MapParams{"min": {"1"}, "max": {"99"}}},
			{Name: "created_at", Function: "date", Params: MapParams{"format": {"2006-01-02 15:04:05"}}},
		},
	})

	fmt.Println(string(res))

	// Output: INSERT INTO people (id, first_name, price, age, created_at) VALUES (1, 'Priscilla', 985.96, 20, '2023-07-08 17:32:57'),(2, 'Ramon', 639.32, 74, '1996-12-29 07:25:24');
}

func TestSQLJSON(t *testing.T) {
	Seed(11)

	AddFuncLookup("jsonperson", Info{
		Category:    "custom",
		Description: "random JSON of a person",
		Example:     `{"first_name":"Bob", "last_name":"Jones"}`,
		Output:      "[]byte",
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {

			v, _ := JSON(&JSONOptions{
				Type: "object",
				Fields: []Field{
					{Name: "first_name", Function: "firstname"},
					{Name: "last_name", Function: "lastname"},
				},
			})

			return v, nil
		},
	})
	defer RemoveFuncLookup("jsonperson")

	res, err := SQL(&SQLOptions{
		Table: "people",
		Count: 2,
		Fields: []Field{
			{Name: "data", Function: "jsonperson"},
		},
	})

	if err != nil {
		t.Fatal(err)
	}

	if res != `INSERT INTO people (data) VALUES ('{"first_name":"Priscilla","last_name":"Thornton"}'),('{"first_name":"Brooke","last_name":"Duncan"}');` {
		t.Errorf("SQL query did not match expected output: %s", res)
	}
}

func TestSQLAll(t *testing.T) {
	Seed(11)

	res, err := SQL(&SQLOptions{
		Table: "people",
		Count: 3,
		Fields: []Field{
			{Name: "id", Function: "autoincrement"},
			{Name: "first_name", Function: "firstname"},
			{Name: "balance", Function: "float32"},
		},
	})

	if err != nil {
		t.Fatal(err)
	}

	// Split by VALUES
	values := strings.Split(res, "VALUES")

	// Check to make sure there are 3 ( and ) symbols
	if strings.Count(values[1], "(") != 3 || strings.Count(values[1], ")") != 3 {
		t.Error("SQL query does not have 3 values")
	}
}

// Values are written straight into the output, so the allocations do not grow with the rows
func TestSQLAllocs(t *testing.T) {
	AddFuncLookup("sqlallocs", Info{
		Category: "custom",
		Output:   "string",
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return "O'Brien", nil },
	})
	defer RemoveFuncLookup("sqlallocs")

	f := New(11)
	allocs := func(count int) float64 {
		so := &SQLOptions{Table: "people", Count: count, Fields: []Field{{Name: "id", Function: "autoincrement"}, {Name: "name", Function: "sqlallocs"}}}
		return testing.AllocsPerRun(20, func() { _, _ = f.SQL(so) })
	}
	if few, many := allocs(10), allocs(1000); many > few+2 {
		t.Errorf("10 rows took %v allocs and 1000 rows took %v", few, many)
	}
}

func BenchmarkSQL(b *testing.B) {
	f := New(11)
	so := &SQLOptions{Table: "people", Count: 100, Fields: []Field{
		{Name: "id", Function: "autoincrement"},
		{Name: "first_name", Function: "firstname"},
		{Name: "price", Function: "price"},
		{Name: "created_at", Function: "pastdate"},
	}}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := f.SQL(so); err != nil {
			b.Fatal(err)
		}
	}
}

func TestSQLTimeValues(t *testing.T) {
	for _, fn := range []string{"pastdate", "futuredate"} {
		got, err := New(11).SQL(&SQLOptions{
			Table:  "events",
			Count:  1,
			Fields: []Field{{Name: "created_at", Function: fn}},
		})
		if err != nil {
			t.Fatal(err)
		}
		stamp, ok := strings.CutPrefix(got, "INSERT INTO events (created_at) VALUES ('")
		if !ok || !strings.HasSuffix(stamp, "');") {
			t.Errorf("%s: expected a quoted timestamp, got %s", fn, got)
			continue
		}
		if _, err := time.Parse(time.RFC3339Nano, strings.TrimSuffix(stamp, "');")); err != nil {
			t.Errorf("%s: %v", fn, err)
		}
	}
}

// The month was written as a string, unlike the day and the year
func TestSQLMonth(t *testing.T) {
	got, err := New(11).SQL(&SQLOptions{Table: "t", Count: 1, Fields: []Field{{Name: "m", Function: "month"}}})
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("INSERT INTO t (m) VALUES (%d);", New(11).Month()); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSQLQuotes(t *testing.T) {
	AddFuncLookup("withquote", Info{
		Category:    "custom",
		Description: "a string with a single quote",
		Example:     "O'Brien",
		Output:      "string",
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return "O'Brien", nil
		},
	})
	defer RemoveFuncLookup("withquote")

	AddFuncLookup("withquotebytes", Info{
		Category:    "custom",
		Description: "bytes with a single quote",
		Example:     "it's",
		Output:      "[]byte",
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return []byte("it's"), nil
		},
	})
	defer RemoveFuncLookup("withquotebytes")

	res, err := SQL(&SQLOptions{
		Table: "people",
		Count: 1,
		Fields: []Field{
			{Name: "last_name", Function: "withquote"},
			{Name: "note", Function: "withquotebytes"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// A single quote inside a string is written twice
	if res != `INSERT INTO people (last_name, note) VALUES ('O''Brien', 'it''s');` {
		t.Errorf("SQL query did not match expected output: %s", res)
	}
}

// sqlStringsClosed reports whether every string in a statement is closed, a doubled quote inside a
// string is part of it
func sqlStringsClosed(sql string) bool {
	inString := false
	for i := 0; i < len(sql); i++ {
		if sql[i] != '\'' {
			continue
		}
		if inString && i+1 < len(sql) && sql[i+1] == '\'' {
			i++
			continue
		}
		inString = !inString
	}
	return !inString
}

// Some names, companies and hobbies have a single quote in them, like Rubik's Cube
func TestSQLGeneratedStringsAreClosed(t *testing.T) {
	f := New(11)
	for range 2000 {
		res, err := f.SQL(&SQLOptions{
			Table: "things",
			Count: 1,
			Fields: []Field{
				{Name: "company", Function: "company"},
				{Name: "hobby", Function: "hobby"},
				{Name: "quote", Function: "quote"},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if !sqlStringsClosed(res) {
			t.Fatalf("A string in the SQL query is not closed: %s", res)
		}
	}
}

func TestSingleSQL(t *testing.T) {
	Seed(11)

	res, err := SQL(&SQLOptions{
		Table: "People",
		Count: 1,
		Fields: []Field{
			{Name: "first_name", Function: "firstname"},
			{Name: "last_name", Function: "lastname"},
		},
	})

	if err != nil {
		t.Fatal(err)
	}

	// Split by VALUES
	values := strings.Split(res, "VALUES")

	// Check to make sure there are 3 ( and ) symbols
	if strings.Count(values[1], "(") != 1 || strings.Count(values[1], ")") != 1 {
		t.Error("SQL query should have 1 value")
	}
}

func TestSQLNoCount(t *testing.T) {
	Seed(11)

	_, err := SQL(&SQLOptions{
		Table: "People",
		Fields: []Field{
			{Name: "first_name", Function: "firstname"},
			{Name: "last_name", Function: "lastname"},
		},
	})

	if err == nil {
		t.Fatal("should have failed for no count")
	}
}

func TestSQLNoFields(t *testing.T) {
	Seed(11)

	_, err := SQL(&SQLOptions{
		Table:  "People",
		Count:  1,
		Fields: []Field{},
	})

	if err == nil {
		t.Fatal("should have failed for no fields")
	}
}

func TestSQLNilFields(t *testing.T) {
	Seed(11)

	_, err := SQL(&SQLOptions{
		Table: "People",
		Count: 1,
	})

	if err == nil {
		t.Fatal("should have failed for nil fields")
	}
}

func TestSQLInvalidFunction(t *testing.T) {
	Seed(11)

	_, err := SQL(&SQLOptions{
		Table: "People",
		Fields: []Field{
			{Name: "thing", Function: "stuff"},
		},
		Count: 1,
	})

	if err == nil {
		t.Fatal("should have failed for invalid function")
	}
}

func TestSQLNilTable(t *testing.T) {
	Seed(11)

	_, err := SQL(&SQLOptions{
		Count: 3,
		Fields: []Field{
			{Name: "first_name", Function: "firstname"},
			{Name: "last_name", Function: "lastname"},
		},
	})

	if err == nil {
		t.Fatal("should have failed for no table")
	}
}

func TestSQLNestedValues(t *testing.T) {
	weighted := NewMapParams()
	for _, option := range []string{"it's", "it's"} {
		weighted.Add("options", option)
		weighted.Add("weights", "1")
	}
	tests := []struct {
		field Field
		want  func(value string) bool
	}{
		{Field{Name: "a", Function: "nicecolors"}, func(value string) bool {
			var colors []string
			return json.Unmarshal([]byte(value), &colors) == nil && len(colors) > 0
		}},
		{Field{Name: "a", Function: "car"}, func(value string) bool {
			var car CarInfo
			return json.Unmarshal([]byte(value), &car) == nil && car.Brand != ""
		}},
		{Field{Name: "a", Function: "map"}, func(value string) bool {
			var m map[string]any
			return json.Unmarshal([]byte(value), &m) == nil && len(m) > 0
		}},
		{Field{Name: "a", Function: "weighted", Params: *weighted}, func(value string) bool {
			return value == "it's"
		}},
	}
	for _, tt := range tests {
		got, err := New(11).SQL(&SQLOptions{Table: "things", Count: 1, Fields: []Field{tt.field}})
		if err != nil {
			t.Fatal(err)
		}
		value, ok := strings.CutPrefix(got, "INSERT INTO things (a) VALUES ('")
		if !ok || !strings.HasSuffix(value, "');") || !sqlStringsClosed(got) {
			t.Errorf("%s: expected a quoted value, got %s", tt.field.Function, got)
			continue
		}
		value = strings.ReplaceAll(strings.TrimSuffix(value, "');"), "''", "'")
		if !tt.want(value) {
			t.Errorf("%s: unexpected value %s", tt.field.Function, value)
		}
	}
}

func TestSQLNilFieldValues(t *testing.T) {
	number := 7
	for _, tc := range []struct {
		name   string
		output string
		value  any
		want   string
	}{
		{"any", "any", nil, "NULL"},
		{"string", "string", nil, "NULL"},
		{"bytes", "[]byte", nil, "NULL"},
		{"nil_pointer", "*int", (*int)(nil), "NULL"},
		{"nil_time_pointer", "*time.Time", (*time.Time)(nil), "NULL"},
		{"pointer", "*int", &number, "'7'"},
		{"text", "string", "NULL", "'NULL'"},
		{"empty_text", "string", "", "''"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			name := "sql_nil_field_values_" + tc.name
			AddFuncLookup(name, Info{Output: tc.output, Generate: func(*Faker, *MapParams, *Info) (any, error) { return tc.value, nil }})
			t.Cleanup(func() { RemoveFuncLookup(name) })

			got, err := New(1).SQL(&SQLOptions{Table: "people", Count: 2, Fields: []Field{{Name: "id", Function: "autoincrement"}, {Name: "value", Function: name}}})
			if err != nil {
				t.Fatal(err)
			}

			want := "INSERT INTO people (id, value) VALUES (1, " + tc.want + "),(2, " + tc.want + ");"
			if got != want {
				t.Fatalf("got %s, want %s", got, want)
			}
		})
	}
}
