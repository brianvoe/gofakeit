package gofakeit

import (
	"encoding/json"
	"testing"
)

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
