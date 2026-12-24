package gofakeit

import "testing"

func TestEmptyIntArrayDefault(t *testing.T) {
	info := Info{Params: []Param{{Field: "values", Type: "[]int", Default: "[]"}}}
	values, err := info.GetIntArray(nil, "values")
	if err != nil || len(values) != 0 {
		t.Fatalf("GetIntArray returned %v, %v", values, err)
	}
}
