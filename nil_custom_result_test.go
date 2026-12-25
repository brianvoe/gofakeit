package gofakeit

import "testing"

func TestNilCustomLookupResult(t *testing.T) {
	AddFuncLookup("nilcustomresult", Info{
		Generate: func(*Faker, *MapParams, *Info) (any, error) { return nil, nil },
	})
	t.Cleanup(func() { RemoveFuncLookup("nilcustomresult") })
	type item struct{ ID int }
	var dst struct {
		Item item `fake:"{nilcustomresult}"`
	}
	if err := New(1).Struct(&dst); err == nil {
		t.Fatal("expected a nil lookup result to return an error")
	}
}
