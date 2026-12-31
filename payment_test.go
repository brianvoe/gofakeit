package gofakeit

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7/data"
)

func ExampleCurrency() {
	Seed(11)
	currency := Currency()
	fmt.Println(currency.Short)
	fmt.Println(currency.Long)

	// Output: UGX
	// Uganda Shilling
}

func ExampleFaker_Currency() {
	f := New(11)
	currency := f.Currency()
	fmt.Println(currency.Short)
	fmt.Println(currency.Long)

	// Output: UGX
	// Uganda Shilling
}

func BenchmarkCurrency(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Currency()
	}
}

func ExampleCurrencyShort() {
	Seed(11)
	fmt.Println(CurrencyShort())

	// Output: UGX
}

func ExampleFaker_CurrencyShort() {
	f := New(11)
	fmt.Println(f.CurrencyShort())

	// Output: UGX
}

func BenchmarkCurrencyShort(b *testing.B) {
	for i := 0; i < b.N; i++ {
		CurrencyShort()
	}
}

func ExampleCurrencyLong() {
	Seed(11)
	fmt.Println(CurrencyLong())

	// Output: Uganda Shilling
}

func ExampleFaker_CurrencyLong() {
	f := New(11)
	fmt.Println(f.CurrencyLong())

	// Output: Uganda Shilling
}

func BenchmarkCurrencyLong(b *testing.B) {
	for i := 0; i < b.N; i++ {
		CurrencyLong()
	}
}

func ExamplePrice() {
	Seed(11)
	fmt.Printf("%.2f", Price(0.8618, 1000))

	// Output: 770.49
}

func ExampleFaker_Price() {
	f := New(11)
	fmt.Printf("%.2f", f.Price(0.8618, 1000))

	// Output: 770.49
}

func BenchmarkPrice(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Price(0, 1000)
	}
}

func ExampleCreditCard() {
	Seed(11)
	ccInfo := CreditCard()
	fmt.Println(ccInfo.Type)
	fmt.Println(ccInfo.Number)
	fmt.Println(ccInfo.Exp)
	fmt.Println(ccInfo.Cvv)

	// Output: Hiper
	// 6375992759890801
	// 11/30
	// 812
}

func ExampleFaker_CreditCard() {
	f := New(11)
	ccInfo := f.CreditCard()
	fmt.Println(ccInfo.Type)
	fmt.Println(ccInfo.Number)
	fmt.Println(ccInfo.Exp)
	fmt.Println(ccInfo.Cvv)

	// Output: Hiper
	// 6375992759890801
	// 11/30
	// 812
}

// The type, the number and the security code of a card all belong to the same card type
func TestCreditCardMatchesItsType(t *testing.T) {
	keys := map[string]string{}
	for key, info := range data.CreditCards {
		keys[info.Display] = key
	}

	f := New(11)
	for range 1000 {
		cc := f.CreditCard()

		key, ok := keys[cc.Type]
		if !ok {
			t.Fatalf("Unknown card type %q", cc.Type)
		}
		info := data.CreditCards[key]

		fitsLength := false
		for _, length := range info.Lengths {
			if uint(len(cc.Number)) == length {
				fitsLength = true
			}
		}
		if !fitsLength {
			t.Errorf("Number %s of a %s card should have one of the lengths %v", cc.Number, cc.Type, info.Lengths)
		}

		startsRight := false
		for _, pattern := range info.Patterns {
			if strings.HasPrefix(cc.Number, strconv.Itoa(int(pattern))) {
				startsRight = true
			}
		}
		if !startsRight {
			t.Errorf("Number %s of a %s card should start with one of %v", cc.Number, cc.Type, info.Patterns)
		}

		if uint(len(cc.Cvv)) != info.Code.Size {
			t.Errorf("Code %s of a %s card should have %d digits", cc.Cvv, cc.Type, info.Code.Size)
		}
	}
}

func BenchmarkCreditCard(b *testing.B) {
	for i := 0; i < b.N; i++ {
		CreditCard()
	}
}

func ExampleCreditCardType() {
	Seed(11)
	fmt.Println(CreditCardType())

	// Output: Hiper
}

func ExampleFaker_CreditCardType() {
	f := New(11)
	fmt.Println(f.CreditCardType())

	// Output: Hiper
}

func BenchmarkCreditCardType(b *testing.B) {
	for i := 0; i < b.N; i++ {
		CreditCardType()
	}
}

func ExampleCreditCardNumber() {
	Seed(11)
	fmt.Println(CreditCardNumber(nil))
	fmt.Println(CreditCardNumber(&CreditCardOptions{Types: []string{"visa", "discover"}}))
	fmt.Println(CreditCardNumber(&CreditCardOptions{Bins: []string{"4111"}}))
	fmt.Println(CreditCardNumber(&CreditCardOptions{Gaps: true}))

	// Output: 6376121252759896
	// 6449344737930519
	// 4111026894059156
	// 6706 2052 5709 6
}

func ExampleFaker_CreditCardNumber() {
	f := New(11)
	fmt.Println(f.CreditCardNumber(nil))
	fmt.Println(f.CreditCardNumber(&CreditCardOptions{Types: []string{"visa", "discover"}}))
	fmt.Println(f.CreditCardNumber(&CreditCardOptions{Bins: []string{"4111"}}))
	fmt.Println(f.CreditCardNumber(&CreditCardOptions{Gaps: true}))

	// Output: 6376121252759896
	// 6449344737930519
	// 4111026894059156
	// 6706 2052 5709 6
}

func TestCreditCardNumber(t *testing.T) {
	for range 100000 {
		if !isLuhn(CreditCardNumber(nil)) {
			t.Error("Number was not luhn")
		}
	}
}

func TestCreditCardNumberLookup(t *testing.T) {
	faker := New(0)
	info := GetFuncLookup("creditcardnumber")

	m := NewMapParams()
	m.Add("gaps", "true")

	_, err := info.Generate(faker, m, info)
	if err != nil {
		t.Fatal(err.Error())
	}

	// t.Fatal(fmt.Sprintf("%s", value.(string)))
}

func BenchmarkCreditCardNumber(b *testing.B) {
	for i := 0; i < b.N; i++ {
		CreditCardNumber(nil)
	}
}

func TestIsLuhn(t *testing.T) {
	// Lets make sure this card is invalid
	if isLuhn("867gfsd5309") {
		t.Error("Card should have failed")
	}

	// Lets make sure this card is valid
	if !isLuhn("4716685826369360") {
		t.Error("Card should not have failed")
	}
}

func ExampleCreditCardExp() {
	Seed(11)
	fmt.Println(CreditCardExp())

	// Output: 11/35
}

func ExampleFaker_CreditCardExp() {
	f := New(11)
	fmt.Println(f.CreditCardExp())

	// Output: 11/35
}

func BenchmarkCreditCardExp(b *testing.B) {
	for i := 0; i < b.N; i++ {
		CreditCardExp()
	}
}

func ExampleCreditCardCvv() {
	Seed(11)
	fmt.Println(CreditCardCvv())

	// Output: 881
}

func ExampleFaker_CreditCardCvv() {
	f := New(11)
	fmt.Println(f.CreditCardCvv())

	// Output: 881
}

func BenchmarkCreditCardCvv(b *testing.B) {
	for i := 0; i < b.N; i++ {
		CreditCardCvv()
	}
}

func ExampleAchRouting() {
	Seed(11)
	fmt.Println(AchRouting())

	// Output: 708125274
}

func ExampleFaker_AchRouting() {
	f := New(11)
	fmt.Println(f.AchRouting())

	// Output: 708125274
}

func TestAchRouting(t *testing.T) {
	f := New(11)

	for range 10000 {
		routing := f.AchRouting()
		if len(routing) != 9 {
			t.Fatalf("routing number %q should have 9 digits", routing)
		}

		digits := make([]int, 9)
		for j, c := range routing {
			if c < '0' || c > '9' {
				t.Fatalf("routing number %q should only have digits", routing)
			}

			digits[j] = int(c - '0')
		}

		// The first two digits are a Federal Reserve routing symbol: 01 to 12, 21 to 32, 61 to 72 or 80
		symbol := digits[0]*10 + digits[1]
		if !(symbol >= 1 && symbol <= 12 || symbol >= 21 && symbol <= 32 || symbol >= 61 && symbol <= 72 || symbol == 80) {
			t.Fatalf("routing number %q starts with %02d", routing, symbol)
		}

		// 3*(d1+d4+d7) + 7*(d2+d5+d8) + (d3+d6+d9) is a multiple of 10
		sum := 3*(digits[0]+digits[3]+digits[6]) + 7*(digits[1]+digits[4]+digits[7]) + digits[2] + digits[5] + digits[8]
		if sum%10 != 0 {
			t.Fatalf("routing number %q has a wrong check digit", routing)
		}
	}
}

func BenchmarkAchRouting(b *testing.B) {
	for i := 0; i < b.N; i++ {
		AchRouting()
	}
}

func ExampleAchAccount() {
	Seed(11)
	fmt.Println(AchAccount())

	// Output: 881252759890
}

func ExampleFaker_AchAccount() {
	f := New(11)
	fmt.Println(f.AchAccount())

	// Output: 881252759890
}

// Digits of a card security code or of an account number can be 0 in front, like 007 and 000123456789:
// about one in ten of them starts with a 0
func TestDigitStringsStartWithZero(t *testing.T) {
	const samples = 30000
	card := func(f *Faker) (string, int) {
		info := f.CreditCard()
		return info.Cvv, len(info.Cvv)
	}

	cases := []struct {
		name   string
		get    func(f *Faker) (string, int)
		length int // 0 when it depends on the card
	}{
		{"CreditCardCvv", func(f *Faker) (string, int) { cvv := f.CreditCardCvv(); return cvv, len(cvv) }, 3},
		{"CreditCard().Cvv", card, 0},
		{"AchAccount", func(f *Faker) (string, int) { acc := f.AchAccount(); return acc, len(acc) }, 12},
	}

	for _, tc := range cases {
		f := New(11)
		zeros := 0
		for range samples {
			value, length := tc.get(f)
			if tc.length != 0 && length != tc.length {
				t.Fatalf("%s: %q has %d digits, want %d", tc.name, value, length, tc.length)
			}

			if strings.Trim(value, "0123456789") != "" {
				t.Fatalf("%s: %q is not made of digits", tc.name, value)
			}

			if value[0] == '0' {
				zeros++
			}
		}

		// 3,000 expected, the limits are more than 11 standard deviations away
		if zeros < samples/10*80/100 || zeros > samples/10*120/100 {
			t.Errorf("%s: %d of %d values start with a 0, about %d expected", tc.name, zeros, samples, samples/10)
		}
	}
}

func BenchmarkAchAccount(b *testing.B) {
	for i := 0; i < b.N; i++ {
		AchAccount()
	}
}

func ExampleBitcoinAddress() {
	Seed(11)
	fmt.Println(BitcoinAddress())

	// Output: 1xkQX2PgaasaHc8wnWLNdMu7rxeU7xS64e
}

func ExampleFaker_BitcoinAddress() {
	f := New(11)
	fmt.Println(f.BitcoinAddress())

	// Output: 1xkQX2PgaasaHc8wnWLNdMu7rxeU7xS64e
}

func TestBitcoinAddress(t *testing.T) {
	f := New(11)

	// 26 to 34 characters from the Base58 alphabet (no 0, O, I and l), starting with 1 or 3
	address := regexp.MustCompile(`^[13][1-9A-HJ-NP-Za-km-z]{25,33}$`)
	for range 10000 {
		got := f.BitcoinAddress()
		if !address.MatchString(got) {
			t.Fatalf("bitcoin address %q is not made of Base58 characters", got)
		}
	}
}

func BenchmarkBitcoinAddress(b *testing.B) {
	for i := 0; i < b.N; i++ {
		BitcoinAddress()
	}
}

func ExampleNanoAddress() {
	Seed(11)
	fmt.Println(NanoAddress())

	// Output: nano_1koum6sgo538q1xha5szj8pwg3jz7ezuzbjo8pjuo5qbjhcaah4x1b54m17w
}

func ExampleFaker_NanoAddress() {
	f := New(11)
	fmt.Println(f.NanoAddress())

	// Output: nano_1koum6sgo538q1xha5szj8pwg3jz7ezuzbjo8pjuo5qbjhcaah4x1b54m17w
}

func TestNanoAddress(t *testing.T) {
	f := New(11)

	// nano_ followed by 60 characters of Nano's base32 alphabet (no 0, 2, l and v), the first being 1 or 3
	address := regexp.MustCompile(`^nano_[13][13-9a-km-uw-z]{59}$`)
	for range 10000 {
		got := f.NanoAddress()
		if !address.MatchString(got) {
			t.Fatalf("nano address %q is not a nano_ address in Nano's base32 alphabet", got)
		}
	}
}

func BenchmarkNanoAddress(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NanoAddress()
	}
}

// The length is known up front, so an address or key allocates only the result
func TestCryptoAllocs(t *testing.T) {
	f := New(11)
	for name, fn := range map[string]func() string{
		"BitcoinAddress":    f.BitcoinAddress,
		"BitcoinPrivateKey": f.BitcoinPrivateKey,
		"NanoAddress":       f.NanoAddress,
	} {
		if got := testing.AllocsPerRun(100, func() { _ = fn() }); got != 1 {
			t.Errorf("%s: %v allocs, want 1", name, got)
		}
	}
}

func ExampleBitcoinPrivateKey() {
	Seed(11)
	fmt.Println(BitcoinPrivateKey())

	// Output: 5JMZxkQX2PgaasaHc8wnWLNdMu7rxeU7xS64ev7RWNinacicPfm
}

func ExampleFaker_BitcoinPrivateKey() {
	f := New(11)
	fmt.Println(f.BitcoinPrivateKey())

	// Output: 5JMZxkQX2PgaasaHc8wnWLNdMu7rxeU7xS64ev7RWNinacicPfm
}

func BenchmarkBitcoinPrivateKey(b *testing.B) {
	for i := 0; i < b.N; i++ {
		BitcoinPrivateKey()
	}
}

func ExampleBankName() {
	Seed(11)
	fmt.Println(BankName())

	// Output: Toronto Dominion Bank
}

func ExampleFaker_BankName() {
	f := New(11)
	fmt.Println(f.BankName())

	// Output: Toronto Dominion Bank
}

func BenchmarkBankName(b *testing.B) {
	for i := 0; i < b.N; i++ {
		BankName()
	}
}

func ExampleBankType() {
	Seed(11)
	fmt.Println(BankType())

	// Output: Savings Bank
}

func ExampleFaker_BankType() {
	f := New(11)
	fmt.Println(f.BankType())

	// Output: Savings Bank
}

func BenchmarkBankType(b *testing.B) {
	for i := 0; i < b.N; i++ {
		BankType()
	}
}

func TestCreditCardNumber_LongBinNoPanic(t *testing.T) {
	// Amex has length 15; a 16-character or 17-character bin previously caused
	// strings.Repeat with negative count and panicking.
	f := New(11)
	num := f.CreditCardNumber(&CreditCardOptions{
		Types: []string{"american-express"},
		Bins:  []string{"3782822463100053"},
	})
	if len(num) != 15 {
		t.Errorf("expected 15 digits for amex, got %d (%q)", len(num), num)
	}
	if !isLuhn(num) {
		t.Errorf("expected valid luhn number, got %q", num)
	}
}

func TestCreditCardNumber_LeadingZeroBin(t *testing.T) {
	f := New(11)
	num := f.CreditCardNumber(&CreditCardOptions{
		Types: []string{"visa"},
		Bins:  []string{"0123"},
	})
	if len(num) != 16 {
		t.Errorf("expected length 16, got %d (%q)", len(num), num)
	}
	if !strings.HasPrefix(num, "0123") {
		t.Errorf("expected prefix '0123', got %q", num)
	}
	if !isLuhn(num) {
		t.Errorf("expected valid luhn number, got %q", num)
	}
}

func TestCreditCardNumber_TypeNames(t *testing.T) {
	// The names CreditCardType returns were not found, so the type was picked at random
	for key, card := range data.CreditCards {
		for seed := uint64(1); seed <= 20; seed++ {
			want := New(seed).CreditCardNumber(&CreditCardOptions{Types: []string{key}, Gaps: true})
			got := New(seed).CreditCardNumber(&CreditCardOptions{Types: []string{card.Display}, Gaps: true})
			if got != want {
				t.Fatalf("type %q with seed %d: got %q, want %q as with %q", card.Display, seed, got, want, key)
			}
		}
	}

	number, err := New(11).Generate("{creditcardnumber:American Express}")
	if err != nil {
		t.Fatal(err)
	}
	if len(number) != 15 || (number[:2] != "34" && number[:2] != "37") {
		t.Errorf("expected an American Express number, got %q", number)
	}
}

func TestPrice_Precision(t *testing.T) {
	f := New(11)

	// Precision test: on master Price(0.29, 0.29) returns 0.28 due to float precision
	if got := f.Price(0.29, 0.29); got != 0.29 {
		t.Errorf("expected exactly 0.29, got %f", got)
	}
}

func TestCreditCardNumber_KeepsLongBin(t *testing.T) {
	f := New(11)
	for _, bin := range []string{"411111111111111", "41111111111199", "4999"} {
		for range 200 {
			got := f.CreditCardNumber(&CreditCardOptions{Types: []string{"visa"}, Bins: []string{bin}})
			if len(got) != 16 || !strings.HasPrefix(got, bin) || !isLuhn(got) {
				t.Fatalf("bin %s: got %s, want 16 digits that start with the bin and pass the luhn check", bin, got)
			}
		}
	}
}

func TestCreditCardNumber_KeepsOptions(t *testing.T) {
	options := CreditCardOptions{Gaps: true}
	New(11).CreditCardNumber(&options)
	if options.Types != nil || options.Bins != nil || !options.Gaps {
		t.Errorf("CreditCardNumber modified options: got %+v", options)
	}
}
