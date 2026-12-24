package gofakeit

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func ExampleDomainName() {
	Seed(11)
	fmt.Println(DomainName())

	// Output: strategicinfrastructures.biz
}

func ExampleFaker_DomainName() {
	f := New(11)
	fmt.Println(f.DomainName())

	// Output: strategicinfrastructures.biz
}

func BenchmarkDomainName(b *testing.B) {
	for i := 0; i < b.N; i++ {
		DomainName()
	}
}

func ExampleDomainSuffix() {
	Seed(11)
	fmt.Println(DomainSuffix())

	// Output: io
}

func ExampleFaker_DomainSuffix() {
	f := New(11)
	fmt.Println(f.DomainSuffix())

	// Output: io
}

func BenchmarkDomainSuffix(b *testing.B) {
	for i := 0; i < b.N; i++ {
		DomainSuffix()
	}
}

func ExampleURL() {
	Seed(11)
	fmt.Println(URL())

	// Output: http://www.deputyinnovative.biz/infrastructures
}

func ExampleFaker_URL() {
	f := New(11)
	fmt.Println(f.URL())

	// Output: http://www.deputyinnovative.biz/infrastructures
}

func ExampleUrlSlug() {
	Seed(11)
	fmt.Println(UrlSlug(3))

	// Output: bathe-regularly-quiver
}

func ExampleFaker_UrlSlug() {
	f := New(11)
	fmt.Println(f.UrlSlug(3))

	// Output: bathe-regularly-quiver
}

func TestUrlSlug(t *testing.T) {
	Seed(11)

	// Test with default (3 words)
	slug := UrlSlug(3)
	parts := strings.Split(slug, "-")
	if len(parts) != 3 {
		t.Errorf("Expected 3 words in slug, got %d: %s", len(parts), slug)
	}

	// Test with different word counts
	for _, count := range []int{1, 2, 5, 10} {
		slug := UrlSlug(count)
		parts := strings.Split(slug, "-")
		if len(parts) != count {
			t.Errorf("Expected %d words in slug, got %d: %s", count, len(parts), slug)
		}
	}

	// Test with 0 or negative (should default to 3)
	for _, count := range []int{0, -1, -10} {
		slug := UrlSlug(count)
		parts := strings.Split(slug, "-")
		if len(parts) != 3 {
			t.Errorf("Expected default 3 words for count %d, got %d: %s", count, len(parts), slug)
		}
	}

	// Test that slug is lowercase and has no spaces
	for range 100 {
		slug := UrlSlug(3)
		if strings.Contains(slug, " ") {
			t.Errorf("Slug should not contain spaces: %s", slug)
		}
		if slug != strings.ToLower(slug) {
			t.Errorf("Slug should be lowercase: %s", slug)
		}
	}

	// Test that slug only has letters and digits split by single hyphens,
	// the word list has "e.g.", "i.e." and "(space)" in it
	valid := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	f := New(11)
	for i := range 20000 {
		slug := f.UrlSlug(1 + i%5)
		if !valid.MatchString(slug) {
			t.Fatalf("Slug should only have letters, digits and hyphens: %s", slug)
		}
	}
}

func BenchmarkUrlSlug(b *testing.B) {
	for i := 0; i < b.N; i++ {
		UrlSlug(3)
	}
}

func TestURLValid(t *testing.T) {
	for range 10000 {
		url := URL()

		// Check if url has spaces in it
		if strings.Contains(url, " ") {
			t.Error("URL has spaces")
		}
	}
}

func BenchmarkURL(b *testing.B) {
	for i := 0; i < b.N; i++ {
		URL()
	}
}

func ExampleHTTPMethod() {
	Seed(11)
	fmt.Println(HTTPMethod())

	// Output: DELETE
}

func ExampleHTTPVersion() {
	Seed(11)
	fmt.Println(HTTPVersion())

	// Output: HTTP/2.0
}

func ExampleFaker_HTTPMethod() {
	f := New(11)
	fmt.Println(f.HTTPMethod())

	// Output: DELETE
}

func ExampleFaker_HTTPVersion() {
	f := New(11)
	fmt.Println(f.HTTPVersion())

	// Output: HTTP/2.0
}

func BenchmarkHTTPMethod(b *testing.B) {
	for i := 0; i < b.N; i++ {
		HTTPMethod()
	}
}

func ExampleIPv4Address() {
	Seed(11)
	fmt.Println(IPv4Address())

	// Output: 180.18.181.251
}

func ExampleFaker_IPv4Address() {
	f := New(11)
	fmt.Println(f.IPv4Address())

	// Output: 180.18.181.251
}

func BenchmarkIPv4Address(b *testing.B) {
	for i := 0; i < b.N; i++ {
		IPv4Address()
	}
}

func ExampleIPv6Address() {
	Seed(11)
	fmt.Println(IPv6Address())

	// Output: ddb4:9212:aab5:87fb:4e33:17a4:f7b9:bf8e
}

func ExampleFaker_IPv6Address() {
	f := New(11)
	fmt.Println(f.IPv6Address())

	// Output: ddb4:9212:aab5:87fb:4e33:17a4:f7b9:bf8e
}

func BenchmarkIPv6Address(b *testing.B) {
	for i := 0; i < b.N; i++ {
		IPv6Address()
	}
}

func ExampleMacAddress() {
	Seed(11)
	fmt.Println(MacAddress())

	// Output: b4:12:b5:fb:33:a4
}

func ExampleFaker_MacAddress() {
	f := New(11)
	fmt.Println(f.MacAddress())

	// Output: b4:12:b5:fb:33:a4
}

func TestMacAddress(t *testing.T) {
	f := New(11)
	format := regexp.MustCompile(`^[0-9a-f]{2}(:[0-9a-f]{2}){5}$`)

	// every octet can be 00 to ff, the highest value used to be left out
	sawFF := make([]bool, 6)
	for range 10000 {
		mac := f.MacAddress()
		if !format.MatchString(mac) {
			t.Fatalf("invalid mac address %q", mac)
		}

		for j, octet := range strings.Split(mac, ":") {
			if octet == "ff" {
				sawFF[j] = true
			}
		}
	}

	for j, saw := range sawFF {
		if !saw {
			t.Errorf("octet %d was never ff in 10000 mac addresses", j+1)
		}
	}
}

func BenchmarkMacAddress(b *testing.B) {
	for i := 0; i < b.N; i++ {
		MacAddress()
	}
}

func ExampleHTTPStatusCode() {
	Seed(11)
	fmt.Println(HTTPStatusCode())

	// Output: 502
}

func ExampleFaker_HTTPStatusCode() {
	f := New(11)
	fmt.Println(f.HTTPStatusCode())

	// Output: 502
}

func BenchmarkHTTPStatusCode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		HTTPStatusCode()
	}
}

func ExampleHTTPStatusCodeSimple() {
	Seed(11)
	fmt.Println(HTTPStatusCodeSimple())

	// Output: 500
}

func ExampleFaker_HTTPStatusCodeSimple() {
	f := New(11)
	fmt.Println(f.HTTPStatusCodeSimple())

	// Output: 500
}

func BenchmarkHTTPStatusCodeSimple(b *testing.B) {
	for i := 0; i < b.N; i++ {
		HTTPStatusCodeSimple()
	}
}

func ExampleLogLevel() {
	Seed(11)
	fmt.Println(LogLevel("")) // This will also use general
	fmt.Println(LogLevel("syslog"))
	fmt.Println(LogLevel("apache"))

	// Output: debug
	// crit
	// alert
}

func ExampleFaker_LogLevel() {
	f := New(11)
	fmt.Println(f.LogLevel("")) // This will also use general
	fmt.Println(f.LogLevel("syslog"))
	fmt.Println(f.LogLevel("apache"))

	// Output: debug
	// crit
	// alert
}

func BenchmarkLogLevel(b *testing.B) {
	for i := 0; i < b.N; i++ {
		LogLevel("general")
	}
}

func ExampleUserAgent() {
	Seed(11)
	fmt.Println(UserAgent())

	// Output: Mozilla/5.0 (Windows 98) AppleWebKit/5360 (KHTML, like Gecko) Chrome/37.0.852.0 Mobile Safari/5360
}

func ExampleFaker_UserAgent() {
	f := New(11)
	fmt.Println(f.UserAgent())

	// Output: Mozilla/5.0 (Windows 98) AppleWebKit/5360 (KHTML, like Gecko) Chrome/37.0.852.0 Mobile Safari/5360
}

func BenchmarkUserAgent(b *testing.B) {
	for i := 0; i < b.N; i++ {
		UserAgent()
	}
}

func TestUserAgent(t *testing.T) {
	for range 100 {
		UserAgent()
	}
}

func ExampleChromeUserAgent() {
	Seed(11)
	fmt.Println(ChromeUserAgent())

	// Output: Mozilla/5.0 (Windows CE) AppleWebKit/5362 (KHTML, like Gecko) Chrome/36.0.820.0 Mobile Safari/5362
}

func ExampleFaker_ChromeUserAgent() {
	f := New(11)
	fmt.Println(f.ChromeUserAgent())

	// Output: Mozilla/5.0 (Windows CE) AppleWebKit/5362 (KHTML, like Gecko) Chrome/36.0.820.0 Mobile Safari/5362
}

func BenchmarkChromeUserAgent(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ChromeUserAgent()
	}
}

func ExampleFirefoxUserAgent() {
	Seed(11)
	fmt.Println(FirefoxUserAgent())

	// Output: Mozilla/5.0 (Windows CE; en-US; rv:1.9.3.20) Gecko/20131107 Firefox/36.0
}

func ExampleFaker_FirefoxUserAgent() {
	f := New(11)
	fmt.Println(f.FirefoxUserAgent())

	// Output: Mozilla/5.0 (Windows CE; en-US; rv:1.9.3.20) Gecko/20131107 Firefox/36.0
}

func TestFirefoxUserAgentGeckoDate(t *testing.T) {
	gecko := regexp.MustCompile(`Gecko/\d{8} Firefox/\d+\.0$`)
	for range 100 {
		if ua := FirefoxUserAgent(); !gecko.MatchString(ua) {
			t.Fatalf("%q should have a Gecko date like 20131107", ua)
		}
	}
}

func BenchmarkFirefoxUserAgent(b *testing.B) {
	for i := 0; i < b.N; i++ {
		FirefoxUserAgent()
	}
}

func ExampleSafariUserAgent() {
	Seed(11)
	fmt.Println(SafariUserAgent())

	// Output: Mozilla/5.0 (Windows; U; Windows NT 6.0) AppleWebKit/536.44.6 (KHTML, like Gecko) Version/4.1 Safari/536.44.6
}

func ExampleFaker_SafariUserAgent() {
	f := New(11)
	fmt.Println(f.SafariUserAgent())

	// Output: Mozilla/5.0 (Windows; U; Windows NT 6.0) AppleWebKit/536.44.6 (KHTML, like Gecko) Version/4.1 Safari/536.44.6
}

func BenchmarkSafariUserAgent(b *testing.B) {
	for i := 0; i < b.N; i++ {
		SafariUserAgent()
	}
}

func ExampleOperaUserAgent() {
	Seed(11)
	fmt.Println(OperaUserAgent())

	// Output: Opera/10.91 (X11; Linux i686; en-US) Presto/2.12.265 Version/11.00
}

func ExampleFaker_OperaUserAgent() {
	f := New(11)
	fmt.Println(f.OperaUserAgent())

	// Output: Opera/10.91 (X11; Linux i686; en-US) Presto/2.12.265 Version/11.00
}

func BenchmarkOperaUserAgent(b *testing.B) {
	for i := 0; i < b.N; i++ {
		OperaUserAgent()
	}
}

func ExampleAPIUserAgent() {
	Seed(11)
	fmt.Println(APIUserAgent())

	// Output: httpie-go/8.1.2
}

func ExampleFaker_APIUserAgent() {
	f := New(11)
	fmt.Println(f.APIUserAgent())

	// Output: httpie-go/8.1.2
}

func BenchmarkAPIUserAgent(b *testing.B) {
	for i := 0; i < b.N; i++ {
		APIUserAgent()
	}
}
