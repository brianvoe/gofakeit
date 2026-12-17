package gofakeit

import (
	"fmt"
)

func ExampleSlice() {
	Seed(11)

	var S []string
	Slice(&S)

	I := make([]int8, 3)
	Slice(&I)

	fmt.Println(S)
	fmt.Println(I)

	// Output: [KKbMlbxqu mwwv WVlPmw AeAwVH Khrx DcxFeWk vChMCeKf BwRtnboOE mWluN]
	// [102 -7 -125]
}

func ExampleFaker_Slice() {
	f := New(11)

	var S []string
	f.Slice(&S)

	I := make([]int8, 3)
	f.Slice(&I)

	fmt.Println(S)
	fmt.Println(I)

	// Output: [KKbMlbxqu mwwv WVlPmw AeAwVH Khrx DcxFeWk vChMCeKf BwRtnboOE mWluN]
	// [102 -7 -125]
}

func ExampleSlice_struct() {
	Seed(11)

	type Basic struct {
		S string `fake:"{firstname}"`
		I int
		F float32
	}

	var B []Basic
	Slice(&B)

	fmt.Println(B)

	// Output: [{Nannie 3680786209731553973 0.27238095} {Gregg 4268594234476337060 0.0051180124} {Hailie -886065561667397867 0.118576884} {Ramon 1365845625386394310 0.27625358} {Roxane -1270804116589421539 0.648698} {Daija 7933890822314871011 0.37052673} {Lance 5542429450337529393 0.36615264} {Rocky 6292602578870227868 0.9382272} {Jace 229639691709918065 0.5914113}]
}

func ExampleFaker_Slice_struct() {
	f := New(11)

	type Basic struct {
		S string `fake:"{firstname}"`
		I int
		F float32
	}

	var B []Basic
	f.Slice(&B)

	fmt.Println(B)

	// Output: [{Nannie 3680786209731553973 0.27238095} {Gregg 4268594234476337060 0.0051180124} {Hailie -886065561667397867 0.118576884} {Ramon 1365845625386394310 0.27625358} {Roxane -1270804116589421539 0.648698} {Daija 7933890822314871011 0.37052673} {Lance 5542429450337529393 0.36615264} {Rocky 6292602578870227868 0.9382272} {Jace 229639691709918065 0.5914113}]
}
