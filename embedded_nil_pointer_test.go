package gofakeit

import "testing"

func TestNilPrivateEmbeddedPointer(t *testing.T) {
	type hidden struct{ ID int }
	var dst struct {
		*hidden
		Label string `fake:"ok"`
	}
	if err := New(1).Struct(&dst); err != nil || dst.hidden != nil || dst.Label != "ok" {
		t.Fatalf("unexpected result: %+v, %v", dst, err)
	}
}
