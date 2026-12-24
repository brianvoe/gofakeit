package gofakeit

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestMapParamsValueReuse(t *testing.T) {
	v := MapParamsValue{"old"}
	for _, tc := range []struct {
		input string
		want  []string
	}{
		{`["a","b"]`, []string{"a", "b"}},
		{`42`, []string{"42"}},
		{`null`, nil},
	} {
		if err := json.Unmarshal([]byte(tc.input), &v); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(v, tc.want) {
			t.Fatalf("decoding %s gave %v, want %v", tc.input, v, tc.want)
		}
	}
}
