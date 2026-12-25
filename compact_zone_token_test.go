package gofakeit

import "testing"

func TestCompactZoneToken(t *testing.T) {
	if got := javaDateTimeFormatToGolangFormat("HHmmsszz:zz"); got != "150405Z07:00" {
		t.Fatalf("got layout %q", got)
	}
	if got := javaDateTimeFormatToGolangFormat("buzz:zz"); got != "buzz:zz" {
		t.Fatalf("changed literal to %q", got)
	}
}
