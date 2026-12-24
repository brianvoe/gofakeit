package gofakeit

import (
	"strconv"
	"testing"
)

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
