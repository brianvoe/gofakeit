package gofakeit

import (
	"fmt"
	"testing"
)

func TestGetAnyWideInteger(t *testing.T) {
	info := Info{Params: []Param{{Field: "n", Type: "any"}}}
	p := MapParams{"n": {"2147483648"}}
	got, err := info.GetAny(&p, "n")
	if err != nil || fmt.Sprint(got) != "2147483648" {
		t.Fatalf("GetAny returned %v, %v", got, err)
	}
}
