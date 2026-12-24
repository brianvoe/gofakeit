package gofakeit

import "testing"

func TestGetAnyJSONObject(t *testing.T) {
	info := Info{Params: []Param{{Field: "data", Type: "any"}}}
	params := MapParams{"data": {`{"key":"value"}`}}
	got, err := info.GetAny(&params, "data")
	obj, ok := got.(map[string]any)
	if err != nil || !ok || obj["key"] != "value" {
		t.Fatalf("GetAny returned %#v, %v", got, err)
	}
}
