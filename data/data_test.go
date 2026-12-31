package data

import (
	"fmt"
	"mime"
	"slices"
	"strings"
	"testing"
)

func TestCurrencyReplacements(t *testing.T) {
	codes, names := Currency["short"], Currency["long"]
	if len(codes) != len(names) {
		t.Fatalf("got %d currency codes and %d names", len(codes), len(names))
	}

	for _, tc := range []struct{ old, code, name string }{
		{"ANG", "XCG", "Caribbean Guilder"},
		{"SLL", "SLE", "Sierra Leone Leone"},
		{"ZWL", "ZWG", "Zimbabwe Gold"},
		// Not a successor, SSP was missing and takes the place of CUC so a seed keeps giving the same currency
		{"CUC", "SSP", "South Sudan Pound"},
	} {
		if slices.Contains(codes, tc.old) {
			t.Errorf("retired currency code %s is still present", tc.old)
		}
		if i := slices.Index(codes, tc.code); i < 0 || names[i] != tc.name {
			t.Errorf("expected %s to be paired with %q", tc.code, tc.name)
		}
	}
}

func TestList(t *testing.T) {
	// List data
	list := List()

	// Should get a filled list of map[string][]string
	if len(list) != len(Data) {
		t.Errorf("Expected %d items, got %d", len(Data), len(list))
	}
}

// A value of a list has no space at either end and no two spaces in a row, the lists are joined with
// other words and a gap would show
func TestListSpacing(t *testing.T) {
	for category, lists := range Data {
		for name, list := range lists {
			for _, value := range list {
				if value == "" || strings.TrimSpace(value) != value || strings.Contains(value, "  ") {
					t.Errorf("%s.%s has the value %q", category, name, value)
				}
			}
		}
	}
}

func TestMimeTypes(t *testing.T) {
	for _, value := range Files["mime_type"] {
		if _, _, err := mime.ParseMediaType(value); err != nil {
			t.Errorf("%q is not a valid mime type: %v", value, err)
		}
	}
}

func ExampleGet() {
	// Get data
	data := Get("person")

	// Print the first name
	fmt.Println(data["prefix"])

	// Output:
	// [Mr. Mrs. Ms. Miss Dr.]
}

func ExampleGet_sub() {
	// Get data
	data := GetSubData("person", "prefix")

	// Print the first name
	fmt.Println(data[0])

	// Output:
	// Mr.
}

func TestGetData(t *testing.T) {
	// Get data
	data := Get("things")

	// Should get empty map
	if len(data) != 0 {
		t.Errorf("Expected 0 things, got %d", len(data))
	}
}

func TestGetSub(t *testing.T) {
	// Get data
	data := GetSubData("things", "cake")

	// Should get empty map
	if len(data) != 0 {
		t.Errorf("Expected 0 things, got %d", len(data))
	}
}

func ExampleSet() {
	// Add data
	Set("desserts", map[string][]string{
		"cake":      {"chocolate", "vanilla"},
		"pie":       {"apple", "pecan"},
		"ice cream": {"strawberry", "vanilla"},
	})
}

func ExampleSetSub() {
	// Add data
	SetSub("desserts", "cake", []string{"chocolate", "vanilla"})
}

func TestAddReplaceRemove(t *testing.T) {
	// Add data
	Set("desserts", map[string][]string{
		"cake":      {"chocolate", "vanilla"},
		"pie":       {"apple", "pecan"},
		"ice cream": {"strawberry", "vanilla"},
	})

	if len(Data["desserts"]) != 3 {
		t.Errorf("Expected 3 desserts, got %d", len(Data["desserts"]))
	}
	if len(Data["desserts"]["cake"]) != 2 {
		t.Errorf("Expected 2 cakes, got %d", len(Data["desserts"]["cake"]))
	}

	// Replace data
	Set("desserts", map[string][]string{
		"cake":      {"carrot", "banana"},
		"pie":       {"cherry", "peach"},
		"ice cream": {"caramel", "rainbow"},
	})

	if len(Data["desserts"]) != 3 {
		t.Errorf("Expected 3 desserts, got %d", len(Data["desserts"]))
	}
	if len(Data["desserts"]["cake"]) != 2 {
		t.Errorf("Expected 2 cakes, got %d", len(Data["desserts"]["cake"]))
	}

	// Remove data
	Remove("desserts")

	if len(Data["desserts"]) != 0 {
		t.Errorf("Expected 0 desserts, got %d", len(Data["desserts"]))
	}
}

func TestAddReplaceRemoveSub(t *testing.T) {
	// Add data
	SetSub("desserts", "cake", []string{"chocolate", "vanilla"})

	if len(Data["desserts"]["cake"]) != 2 {
		t.Errorf("Expected 2 cakes, got %d", len(Data["desserts"]["cake"]))
	}

	// Replace data
	SetSub("desserts", "cake", []string{"carrot", "banana"})

	if len(Data["desserts"]["cake"]) != 2 {
		t.Errorf("Expected 2 cakes, got %d", len(Data["desserts"]["cake"]))
	}

	// Remove data
	RemoveSub("desserts", "cake")

	if len(Data["desserts"]["cake"]) != 0 {
		t.Errorf("Expected 0 cakes, got %d", len(Data["desserts"]["cake"]))
	}
}

func TestTrailingSpaces(t *testing.T) {
	assertSpaces := func(selector, str string) {
		t.Helper()
		if str != strings.Trim(str, " ") {
			t.Errorf("In %s dataset: %q has leading or trailing space", selector, str)
		}
	}

	for dataKey, data := range Data {
		for key, values := range data {
			assertSpaces(dataKey, key)
			for _, v := range values {
				assertSpaces(dataKey, v)
			}
		}
	}
}
