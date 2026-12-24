package gofakeit

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func ExampleUsername() {
	Seed(11)
	fmt.Println(Username())

	// Output: Gregg812
}

func ExampleFaker_Username() {
	f := New(11)
	fmt.Println(f.Username())

	// Output: Gregg812
}

func TestUsernameHasNoSpaces(t *testing.T) {
	f := New(11)
	for range 10000 {
		if username := f.Username(); strings.Contains(username, " ") {
			t.Fatalf("Username %q should not contain spaces", username)
		}
	}
}

func TestUsernameCharacters(t *testing.T) {
	allowed := regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	f := New(11)
	for range 10000 {
		if username := f.Username(); !allowed.MatchString(username) {
			t.Fatalf("Username %q should only contain letters, digits, dots, underscores and hyphens", username)
		}
	}
}

func BenchmarkUsername(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Username()
	}
}

func TestPassword(t *testing.T) {
	length := 10

	pass := Password(true, true, true, true, true, length)

	if len(pass) != length {
		t.Error("Password length does not equal requested length")
	}

	// Test fully empty
	pass = Password(false, false, false, false, false, length)
	if pass == "" {
		t.Error("Password should not be empty")
	}

	// Test it doesnt start or end with a space
	for range 1000 {
		pass = Password(true, true, true, true, true, length)
		if pass[0] == ' ' || pass[len(pass)-1] == ' ' {
			t.Error("Password should not start or end with a space")
		}
	}
}

func TestPasswordCharacterSetGuarantee(t *testing.T) {
	// Every generated password must contain at least one character from each
	// enabled character set, regardless of length or randomness.
	lower, upper, numeric, special, space := true, true, true, true, true
	for i := range 1000 {
		pass := Password(lower, upper, numeric, special, space, 8)

		var hasLower, hasUpper, hasNumeric, hasSpecial, hasSpace bool
		for _, c := range pass {
			if strings.ContainsRune(lowerStr, c) {
				hasLower = true
			}
			if strings.ContainsRune(upperStr, c) {
				hasUpper = true
			}
			if strings.ContainsRune(numericStr, c) {
				hasNumeric = true
			}
			if strings.ContainsRune(specialSafeStr, c) {
				hasSpecial = true
			}
			if strings.ContainsRune(spaceStr, c) {
				hasSpace = true
			}
		}

		if !hasLower {
			t.Errorf("iteration %d: password %q missing lowercase character", i, pass)
		}
		if !hasUpper {
			t.Errorf("iteration %d: password %q missing uppercase character", i, pass)
		}
		if !hasNumeric {
			t.Errorf("iteration %d: password %q missing numeric character", i, pass)
		}
		if !hasSpecial {
			t.Errorf("iteration %d: password %q missing special character", i, pass)
		}
		if !hasSpace {
			t.Errorf("iteration %d: password %q missing space character", i, pass)
		}
	}
}

func ExamplePassword() {
	Seed(11)
	fmt.Println(Password(true, false, false, false, false, 32))
	fmt.Println(Password(false, true, false, false, false, 32))
	fmt.Println(Password(false, false, true, false, false, 32))
	fmt.Println(Password(false, false, false, true, false, 32))
	fmt.Println(Password(true, true, true, true, true, 32))
	fmt.Println(Password(true, true, true, true, true, 4))

	// Output: bakyxpaaiytqtynbqyfssyhweynxkxhf
	// DPETVGIXXHDGKFXKBZEAQRKZRFDCWVWC
	// 98102640783120607214363311930963
	// --*!_---!__!@--.!_.!@*--@.@__*@*
	// .P96L B7  r3p!!f9gzV 0hv*PNR7c v
	// t4H -
}

func ExampleFaker_Password() {
	f := New(11)
	fmt.Println(f.Password(true, false, false, false, false, 32))
	fmt.Println(f.Password(false, true, false, false, false, 32))
	fmt.Println(f.Password(false, false, true, false, false, 32))
	fmt.Println(f.Password(false, false, false, true, false, 32))
	fmt.Println(f.Password(true, true, true, true, true, 32))
	fmt.Println(f.Password(true, true, true, true, true, 4))

	// Output: bakyxpaaiytqtynbqyfssyhweynxkxhf
	// DPETVGIXXHDGKFXKBZEAQRKZRFDCWVWC
	// 98102640783120607214363311930963
	// --*!_---!__!@--.!_.!@*--@.@__*@*
	// .P96L B7  r3p!!f9gzV 0hv*PNR7c v
	// t4H -
}

func BenchmarkPassword(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Password(true, true, true, true, true, 50)
	}
}

// FuzzPassword: any flags and length must not panic; length capped to limit alloc.
func FuzzPassword(f *testing.F) {
	for _, flags := range []uint8{0x00, 0x01, 0xff, 0x1f} {
		f.Add(flags, uint16(0))
		f.Add(flags, uint16(128))
	}
	f.Fuzz(func(t *testing.T, flags uint8, num uint16) {
		n := int(num)
		const maxLen = 4096
		if n > maxLen {
			n = maxLen
		}
		lower := flags&1 != 0
		upper := flags&2 != 0
		numeric := flags&4 != 0
		special := flags&8 != 0
		space := flags&16 != 0
		_ = New(0).Password(lower, upper, numeric, special, space, n)
	})
}
