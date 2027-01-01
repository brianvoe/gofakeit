package gofakeit

import (
	"fmt"
	"testing"
	"time"
)

func init() {
	// Seeded examples and struct tests expect the year range and card
	// expiration dates from 2026, regardless of when the tests run.
	currentYear = 2026
	cardExpiryBaseYear = func() int { return currentYear }
}

func ExampleDate() {
	Seed(11)
	fmt.Println(Date())

	// Output: 2013-11-07 04:31:13.726582492 +0000 UTC
}

func ExampleFaker_Date() {
	f := New(11)
	fmt.Println(f.Date())

	// Output: 2013-11-07 04:31:13.726582492 +0000 UTC
}

func TestDateLookup(t *testing.T) {
	info := GetFuncLookup("date")
	for _, o := range info.Params[0].Options {
		mapParams := NewMapParams()
		mapParams.Add("format", o)
		val, _ := info.Generate(GlobalFaker, mapParams, info)
		if val == "" {
			t.Error("value was empty")
		}
	}
}

func BenchmarkDate(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Date()
	}
}

func ExamplePastDate() {
	Seed(11)
	fmt.Println(PastDate())
}

func ExampleFaker_PastDate() {
	f := New(11)
	fmt.Println(f.PastDate())
}

func TestPastDate(t *testing.T) {
	now := time.Now()
	pastDate := PastDate()
	if now.Before(pastDate) {
		t.Error("Expected time from past, got: ", pastDate)
	}
}

func BenchmarkPastDate(b *testing.B) {
	for i := 0; i < b.N; i++ {
		PastDate()
	}
}

func ExampleFutureDate() {
	Seed(11)
	fmt.Println(FutureDate())
}

func ExampleFaker_FutureDate() {
	f := New(11)
	fmt.Println(f.FutureDate())
}

func TestFutureDate(t *testing.T) {
	now := time.Now()
	futureDate := FutureDate()
	if now.After(futureDate) {
		t.Error("Expected time from future, got: ", futureDate)
	}
}

func BenchmarkFutureDate(b *testing.B) {
	for i := 0; i < b.N; i++ {
		FutureDate()
	}
}

// Dates in a template used to end with the clock reading of time.Now, like "+0200 EET m=+43200.001300521"
func TestPastAndFutureDateText(t *testing.T) {
	for _, template := range []string{"{pastdate}", "{futuredate}"} {
		got, err := New(11).Generate(template)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := time.Parse("2006-01-02 15:04:05.999999999 -0700 MST", got); err != nil {
			t.Errorf("%s: %v", template, err)
		}
	}
}

func ExampleDateRange() {
	Seed(11)
	fmt.Println(DateRange(time.Unix(0, 484633944473634951), time.Unix(0, 1431318744473668209))) // May 10, 1985 years to May 10, 2015
	// Output: 2012-03-26 09:20:49.250961474 +0000 UTC
}

func ExampleFaker_DateRange() {
	f := New(11)
	fmt.Println(f.DateRange(time.Unix(0, 484633944473634951), time.Unix(0, 1431318744473668209))) // May 10, 1985 years to May 10, 2015
	// Output: 2012-03-26 09:20:49.250961474 +0000 UTC
}

func TestDateRangeGenerate(t *testing.T) {
	original := GlobalFaker
	GlobalFaker = New(1234)
	t.Cleanup(func() { GlobalFaker = original })

	got, err := New(11).Generate("{daterange:2020-01-01,2030-01-01,yyyy-MM-dd}")
	if err != nil {
		t.Fatal(err)
	}
	if want := "2028-12-16"; got != want {
		t.Errorf("Expected %s, got %s", want, got)
	}
}

func TestTimeRangeGenerate(t *testing.T) {
	f := New(11)
	for range 200 {
		got, err := f.Generate("{timerange:10:00,12:00,15:04}")
		if err != nil {
			t.Fatal(err)
		}
		if got < "10:00" || got > "12:00" {
			t.Fatalf("Expected time between 10:00 and 12:00, got %s", got)
		}
	}
}

func TestDateRange_YearsAndClockOnly(t *testing.T) {
	f := New(11)

	// Clock-only times (Year 0)
	t1, _ := time.Parse("15:04", "09:00")
	t2, _ := time.Parse("15:04", "17:00")
	for range 100 {
		res := f.DateRange(t1, t2)
		if res.Before(t1) || res.After(t2) {
			t.Fatalf("expected result between %v and %v, got %v", t1, t2, res)
		}
		clock := res.Format("15:04")
		if clock < "09:00" || clock > "17:00" {
			t.Fatalf("expected clock between 09:00 and 17:00, got %s", clock)
		}
		if res.Year() != 0 {
			t.Fatalf("expected year 0 for clock-only layout, got year %d", res.Year())
		}
	}

	// Historical dates before 1678
	d1 := time.Date(1500, 1, 1, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(1600, 1, 1, 0, 0, 0, 0, time.UTC)
	for range 100 {
		res := f.DateRange(d1, d2)
		if res.Before(d1) || res.After(d2) {
			t.Fatalf("expected result between %v and %v, got %v", d1, d2, res)
		}
	}

	// Future dates after 2261
	d3 := time.Date(2500, 1, 1, 0, 0, 0, 0, time.UTC)
	d4 := time.Date(2600, 1, 1, 0, 0, 0, 0, time.UTC)
	for range 100 {
		res := f.DateRange(d3, d4)
		if res.Before(d3) || res.After(d4) {
			t.Fatalf("expected result between %v and %v, got %v", d3, d4, res)
		}
	}

	// Dates crossing window (1600 to 2026)
	d5 := time.Date(1600, 1, 1, 0, 0, 0, 0, time.UTC)
	d6 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for range 100 {
		res := f.DateRange(d5, d6)
		if res.Before(d5) || res.After(d6) {
			t.Fatalf("expected result between %v and %v, got %v", d5, d6, res)
		}
	}
}

func BenchmarkDateRange(b *testing.B) {
	for i := 0; i < b.N; i++ {
		DateRange(time.Now().AddDate(-30, 0, 0), time.Now())
	}
}

func ExampleMonth() {
	Seed(11)
	fmt.Println(Month())

	// Output: 11
}

func ExampleFaker_Month() {
	f := New(11)
	fmt.Println(f.Month())

	// Output: 11
}

func BenchmarkMonth(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Month()
	}
}

func ExampleMonthString() {
	Seed(11)
	fmt.Println(MonthString())

	// Output: November
}

func ExampleFaker_MonthString() {
	f := New(11)
	fmt.Println(f.MonthString())

	// Output: November
}

func BenchmarkMonthString(b *testing.B) {
	for i := 0; i < b.N; i++ {
		MonthString()
	}
}

func ExampleWeekDay() {
	Seed(11)
	fmt.Println(WeekDay())

	// Output: Saturday
}

func ExampleFaker_WeekDay() {
	f := New(11)
	fmt.Println(f.WeekDay())

	// Output: Saturday
}

func BenchmarkWeekDay(b *testing.B) {
	for i := 0; i < b.N; i++ {
		WeekDay()
	}
}

func ExampleDay() {
	Seed(11)
	fmt.Println(Day())

	// Output: 28
}

func ExampleFaker_Day() {
	f := New(11)
	fmt.Println(f.Day())

	// Output: 28
}

func BenchmarkDay(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Day()
	}
}

func ExampleYear() {
	Seed(11)
	fmt.Println(Year())

	// Output: 2013
}

func ExampleFaker_Year() {
	f := New(11)
	fmt.Println(f.Year())

	// Output: 2013
}

func BenchmarkYear(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Year()
	}
}

func ExampleHour() {
	Seed(11)
	fmt.Println(Hour())

	// Output: 21
}

func ExampleFaker_Hour() {
	f := New(11)
	fmt.Println(f.Hour())

	// Output: 21
}

func BenchmarkHour(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Hour()
	}
}

func ExampleMinute() {
	Seed(11)
	fmt.Println(Minute())

	// Output: 53
}

func ExampleFaker_Minute() {
	f := New(11)
	fmt.Println(f.Minute())

	// Output: 53
}

func BenchmarkMinute(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Minute()
	}
}

func ExampleSecond() {
	Seed(11)
	fmt.Println(Second())

	// Output: 53
}

func ExampleFaker_Second() {
	f := New(11)
	fmt.Println(f.Second())

	// Output: 53
}

func BenchmarkSecond(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Second()
	}
}

func ExampleNanoSecond() {
	Seed(11)
	fmt.Println(NanoSecond())

	// Output: 895883936
}

func ExampleFaker_NanoSecond() {
	f := New(11)
	fmt.Println(f.NanoSecond())

	// Output: 895883936
}

func BenchmarkNanoSecond(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NanoSecond()
	}
}

func ExampleTimeZone() {
	Seed(11)
	fmt.Println(TimeZone())

	// Output: West Pacific Standard Time
}

func ExampleFaker_TimeZone() {
	f := New(11)
	fmt.Println(f.TimeZone())

	// Output: West Pacific Standard Time
}

func BenchmarkTimeZone(b *testing.B) {
	for i := 0; i < b.N; i++ {
		TimeZone()
	}
}

func ExampleTimeZoneFull() {
	Seed(11)
	fmt.Println(TimeZoneFull())

	// Output: (UTC+10:00) Guam, Port Moresby
}

func ExampleFaker_TimeZoneFull() {
	f := New(11)
	fmt.Println(f.TimeZoneFull())

	// Output: (UTC+10:00) Guam, Port Moresby
}

func BenchmarkTimeZoneFull(b *testing.B) {
	for i := 0; i < b.N; i++ {
		TimeZoneFull()
	}
}

func ExampleTimeZoneAbv() {
	Seed(11)
	fmt.Println(TimeZoneAbv())

	// Output: WPST
}

func ExampleFaker_TimeZoneAbv() {
	f := New(11)
	fmt.Println(f.TimeZoneAbv())

	// Output: WPST
}

func BenchmarkTimeZoneAbv(b *testing.B) {
	for i := 0; i < b.N; i++ {
		TimeZoneAbv()
	}
}

func ExampleTimeZoneOffset() {
	Seed(11)
	fmt.Println(TimeZoneOffset())

	// Output: 10
}

func ExampleFaker_TimeZoneOffset() {
	f := New(11)
	fmt.Println(f.TimeZoneOffset())

	// Output: 10
}

func BenchmarkTimeZoneOffset(b *testing.B) {
	for i := 0; i < b.N; i++ {
		TimeZoneOffset()
	}
}

func ExampleTimeZoneRegion() {
	Seed(11)
	fmt.Println(TimeZoneRegion())

	// Output: Indian/Chagos
}

func ExampleFaker_TimeZoneRegion() {
	f := New(11)
	fmt.Println(f.TimeZoneRegion())

	// Output: Indian/Chagos
}

func BenchmarkTimeZoneRegion(b *testing.B) {
	for i := 0; i < b.N; i++ {
		TimeZoneRegion()
	}
}

func TestJavaDateTimeFormatToGolangFormat(t *testing.T) {
	tests := []struct{ in, out string }{
		{in: "yyyy-MM-dd", out: "2006-01-02"},
		{in: "yyyy/MM/dd", out: "2006/01/02"},
		{in: "MM/dd/yyyy", out: "01/02/2006"},
		{in: "dd/MM/yyyy", out: "02/01/2006"},
		{in: "dd.MM.yyyy", out: "02.01.2006"},
		{in: "yyyy-MM-dd HH:mm:ss", out: "2006-01-02 15:04:05"},
		{in: "yyyy-MM-dd'T'HH:mm:ss", out: "2006-01-02T15:04:05"},
		{in: "dd MMMM yyyy", out: "02 January 2006"},
		{in: "dd MMM yyyy", out: "02 Jan 2006"},
		{in: "EEEE, dd MMMM yyyy HH:mm:ss", out: "Monday, 02 January 2006 15:04:05"},
		{in: "yyyy-MM-dd hh:mm:ss a", out: "2006-01-02 03:04:05 pm"},
		{in: "yyyy-MM-dd hh:mm:ss aa", out: "2006-01-02 03:04:05 PM"},
		{in: "yyyy-MM-dd HH:mm:ss Z", out: "2006-01-02 15:04:05 -07"},
		{in: "yyyyMMdd", out: "20060102"},
		{in: "yyyyMMddHHmmss", out: "20060102150405"},
		{in: "yyyyMMdd'T'HHmmss", out: "20060102T150405"},
		{in: "yyyy-MM-ddTHH:mm:ss", out: "2006-01-02T15:04:05"},
		{in: "yyyy-MM-ddTHH:mm:ssZ", out: "2006-01-02T15:04:05-07"},
		{in: "yyyyMMddTHHmmss", out: "20060102T150405"},
		{in: "ddMMMyyyy", out: "02Jan2006"},
		{in: "HH:mmZ", out: "15:04-07"},
		{in: "EEE, d MMM yyyy HH:mm:ss Z", out: "Mon, 2 Jan 2006 15:04:05 -07"},
		{in: "EE dd/MM", out: "Mon 02/01"},
		{in: "EEEddMMM", out: "Mon02Jan"},
		{in: "yyyy-MM-dd HH:mm:ss.S", out: "2006-01-02 15:04:05.0"},
		{in: "yyyy-MM-dd HH:mm:ss.SS", out: "2006-01-02 15:04:05.00"},
		{in: "yyyy-MM-dd HH:mm:ss,SSSSSS", out: "2006-01-02 15:04:05,000000"},
		{in: "yyyy-MM-dd HH:mm:ss.SSSSSSSSS", out: "2006-01-02 15:04:05.000000000"},
		{in: "yyyy-MM-dd HH:mm:ss zzz", out: "2006-01-02 15:04:05 MST"},
		{in: "yyyy-MM-dd'T'HH:mm:ssX", out: "2006-01-02T15:04:05Z07"},
		{in: "yyyyMMdd'T'HHmmssXX", out: "20060102T150405Z0700"},
		{in: "yyyy-MM-dd'T'HH:mm:ss.SSSXXX", out: "2006-01-02T15:04:05.000Z07:00"},
		{in: "day dd", out: "day 02"},
		{in: "São Paulo, 02/01/2006", out: "São Paulo, 02/01/2006"},
		{in: "20060102", out: "20060102"},
		{in: "02 January 2006", out: "02 January 2006"},
		{in: "January 02, 2006", out: "January 02, 2006"},
		{in: "02 Jan 2006", out: "02 Jan 2006"},
		{in: "Monday, 02 January 2006", out: "Monday, 02 January 2006"},
		{in: "Mon, 02 Jan 2006 15:04:05 MST", out: "Mon, 02 Jan 2006 15:04:05 MST"},
		{in: "2006-01-02 03:04:05 PM", out: "2006-01-02 03:04:05 PM"},
		{in: "2006-01-02T15:04:05Z07:00", out: "2006-01-02T15:04:05Z07:00"},
		{in: "2006-01-02", out: "2006-01-02"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := javaDateTimeFormatToGolangFormat(tt.in); got != tt.out {
				t.Fatalf("javaDateTimeFormatToGolangFormat(%q) = %q, want %q", tt.in, got, tt.out)
			}
		})
	}
}

// The conversion runs for every date with a format, so it allocates only the result, and
// nothing when the format is already a Go layout
func TestCompactZoneToken(t *testing.T) {
	// zz:zz can follow another token without a separator
	for format, want := range map[string]string{
		"HHmmsszz:zz":                "150405Z07:00",
		"yyyy-MM-dd'T'HH:mm:sszz:zz": "2006-01-02T15:04:05Z07:00",
		"HH:mm:ss.SSSzz:zz":          "15:04:05.000Z07:00",
		"buzz:zz":                    "buzz:zz",
	} {
		if got := javaDateTimeFormatToGolangFormat(format); got != want {
			t.Errorf("%s: got layout %q, want %q", format, got, want)
		}
	}
}

func TestJavaDateTimeFormatAllocs(t *testing.T) {
	for in, want := range map[string]float64{
		"2006-01-02T15:04:05Z07:00":       0,
		"Monday, 02 January 2006":         0,
		"yyyy-MM-dd HH:mm:ss":             1,
		"yyyyMMddHHmmss":                  1,
		"EEEE, dd MMMM yyyy 'at' hh:mm a": 1,
	} {
		if got := testing.AllocsPerRun(100, func() { _ = javaDateTimeFormatToGolangFormat(in) }); got != want {
			t.Errorf("%q: %v allocs, want %v", in, got, want)
		}
	}
}

func BenchmarkJavaDateTimeFormatToGolangFormat(b *testing.B) {
	for _, in := range []string{"yyyy-MM-dd HH:mm:ss", "yyyyMMddHHmmss", "EEEE, dd MMMM yyyy 'at' hh:mm a", "2006-01-02T15:04:05Z07:00"} {
		b.Run(in, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = javaDateTimeFormatToGolangFormat(in)
			}
		})
	}
}

func TestUnpaddedTimeFormat(t *testing.T) {
	tests := []struct {
		in, out string
		ok      bool
	}{
		{in: "2006-01-02", out: "2006-1-2", ok: true},
		{in: "2006/01/02", out: "2006/1/2", ok: true},
		{in: "01/02/2006", out: "1/2/2006", ok: true},
		{in: "02/01/2006", out: "2/1/2006", ok: true},
		{in: "02.01.2006", out: "2.1.2006", ok: true},
		{in: "02 January 2006", out: "2 January 2006", ok: true},
		{in: "2006-01-02 15:04:05", out: "2006-1-2 15:4:5", ok: true},
		{in: "2006-01-02 03:04:05 PM", out: "2006-1-2 3:4:5 PM", ok: true},
		{in: "2006-01-02T15:04:05Z07:00", out: "2006-1-2T15:4:5Z07:00", ok: true},
		{in: "Mon, 02 Jan 2006 15:04:05 MST", out: "Mon, 2 Jan 2006 15:4:5 MST", ok: true},
		{in: "15:04:05.000", out: "15:4:5.000", ok: true},
		{in: "2006-1-2", ok: false},
		{in: "20060102", ok: false},
		{in: "20060102150405", ok: false},
		{in: "2006-0102", ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got, ok := unpaddedTimeFormat(tt.in)
			if ok != tt.ok || (tt.ok && got != tt.out) {
				t.Fatalf("unpaddedTimeFormat(%q) = %q, %v; want %q, %v", tt.in, got, ok, tt.out, tt.ok)
			}
		})
	}
}
