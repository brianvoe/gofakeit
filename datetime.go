package gofakeit

import (
	"strconv"
	"strings"
	"time"
)

var currentYear = time.Now().Year()

// Date will generate a random time.Time struct
func Date() time.Time { return date(GlobalFaker) }

// Date will generate a random time.Time struct
func (f *Faker) Date() time.Time { return date(f) }

func date(f *Faker) time.Time {
	return time.Date(year(f), time.Month(month(f)), day(f), hour(f), minute(f), second(f), nanoSecond(f), time.UTC)
}

// PastDate will generate a random past time.Time struct
func PastDate() time.Time { return pastDate(GlobalFaker) }

// PastDate will generate a random past time.Time struct
func (f *Faker) PastDate() time.Time { return pastDate(f) }

func pastDate(f *Faker) time.Time {
	// Round removes the clock reading, which would be part of the text of the date
	return time.Now().Round(0).Add(time.Hour * -time.Duration(number(f, 1, 12)))
}

// FutureDate will generate a random future time.Time struct
func FutureDate() time.Time { return futureDate(GlobalFaker) }

// FutureDate will generate a random future time.Time struct
func (f *Faker) FutureDate() time.Time { return futureDate(f) }

func futureDate(f *Faker) time.Time {
	return time.Now().Round(0).Add(time.Hour * time.Duration(number(f, 1, 12)))
}

// DateRange will generate a random time.Time struct between a start and end date
func DateRange(start, end time.Time) time.Time { return dateRange(GlobalFaker, start, end) }

// DateRange will generate a random time.Time struct between a start and end date
func (f *Faker) DateRange(start, end time.Time) time.Time { return dateRange(f, start, end) }

func inNanoWindow(t time.Time) bool {
	y := t.Year()
	return y >= 1678 && y <= 2261
}

func dateRange(f *Faker, start time.Time, end time.Time) time.Time {
	if inNanoWindow(start) && inNanoWindow(end) {
		return time.Unix(0, randInt64Range(f, start.UnixNano(), end.UnixNano())).UTC()
	}

	if start.After(end) {
		start, end = end, start
	}

	startSec := start.Unix()
	endSec := end.Unix()
	sec := randInt64Range(f, startSec, endSec)

	var nano int64
	if startSec == endSec {
		nano = randInt64Range(f, int64(start.Nanosecond()), int64(end.Nanosecond()))
	} else if sec == startSec {
		nano = randInt64Range(f, int64(start.Nanosecond()), 999999999)
	} else if sec == endSec {
		nano = randInt64Range(f, 0, int64(end.Nanosecond()))
	} else {
		nano = int64(f.IntN(1000000000))
	}

	return time.Unix(sec, nano).UTC()
}

// NanoSecond will generate a random nano second
func NanoSecond() int { return nanoSecond(GlobalFaker) }

// NanoSecond will generate a random nano second
func (f *Faker) NanoSecond() int { return nanoSecond(f) }

func nanoSecond(f *Faker) int { return number(f, 0, 999999999) }

// Second will generate a random second
func Second() int { return second(GlobalFaker) }

// Second will generate a random second
func (f *Faker) Second() int { return second(f) }

func second(f *Faker) int { return number(f, 0, 59) }

// Minute will generate a random minute
func Minute() int { return minute(GlobalFaker) }

// Minute will generate a random minute
func (f *Faker) Minute() int { return minute(f) }

func minute(f *Faker) int { return number(f, 0, 59) }

// Hour will generate a random hour - in military time
func Hour() int { return hour(GlobalFaker) }

// Hour will generate a random hour - in military time
func (f *Faker) Hour() int { return hour(f) }

func hour(f *Faker) int { return number(f, 0, 23) }

// Day will generate a random day between 1 - 31
func Day() int { return day(GlobalFaker) }

// Day will generate a random day between 1 - 31
func (f *Faker) Day() int { return day(f) }

func day(f *Faker) int { return number(f, 1, 31) }

// WeekDay will generate a random weekday string (Monday-Sunday)
func WeekDay() string { return weekDay(GlobalFaker) }

// WeekDay will generate a random weekday string (Monday-Sunday)
func (f *Faker) WeekDay() string { return weekDay(f) }

func weekDay(f *Faker) string { return time.Weekday(number(f, 0, 6)).String() }

// Month will generate a random month int
func Month() int { return month(GlobalFaker) }

// Month will generate a random month int
func (f *Faker) Month() int { return month(f) }

func month(f *Faker) int { return number(f, 1, 12) }

// MonthString will generate a random month string
func MonthString() string { return monthString(GlobalFaker) }

// MonthString will generate a random month string
func (f *Faker) MonthString() string { return monthString(f) }

func monthString(f *Faker) string { return time.Month(number(f, 1, 12)).String() }

// Year will generate a random year between 1900 - current year
func Year() int { return year(GlobalFaker) }

// Year will generate a random year between 1900 - current year
func (f *Faker) Year() int { return year(f) }

func year(f *Faker) int { return number(f, 1900, currentYear) }

// TimeZone will select a random timezone string
func TimeZone() string { return timeZone(GlobalFaker) }

// TimeZone will select a random timezone string
func (f *Faker) TimeZone() string { return timeZone(f) }

func timeZone(f *Faker) string { return getRandValue(f, []string{"timezone", "text"}) }

// TimeZoneFull will select a random full timezone string
func TimeZoneFull() string { return timeZoneFull(GlobalFaker) }

// TimeZoneFull will select a random full timezone string
func (f *Faker) TimeZoneFull() string { return timeZoneFull(f) }

func timeZoneFull(f *Faker) string { return getRandValue(f, []string{"timezone", "full"}) }

// TimeZoneRegion will select a random region style timezone string, e.g. "America/Chicago"
func TimeZoneRegion() string { return timeZoneRegion(GlobalFaker) }

// TimeZoneRegion will select a random region style timezone string, e.g. "America/Chicago"
func (f *Faker) TimeZoneRegion() string { return timeZoneRegion(f) }

func timeZoneRegion(f *Faker) string { return getRandValue(f, []string{"timezone", "region"}) }

// TimeZoneAbv will select a random timezone abbreviation string
func TimeZoneAbv() string { return timeZoneAbv(GlobalFaker) }

// TimeZoneAbv will select a random timezone abbreviation string
func (f *Faker) TimeZoneAbv() string { return timeZoneAbv(f) }

func timeZoneAbv(f *Faker) string { return getRandValue(f, []string{"timezone", "abr"}) }

// TimeZoneOffset will select a random timezone offset
func TimeZoneOffset() float32 { return timeZoneOffset(GlobalFaker) }

// TimeZoneOffset will select a random timezone offset
func (f *Faker) TimeZoneOffset() float32 { return timeZoneOffset(f) }

func timeZoneOffset(f *Faker) float32 {
	value, _ := strconv.ParseFloat(getRandValue(f, []string{"timezone", "offset"}), 32)
	return float32(value)
}

// javaToGoTimeTokens are Java date tokens mapped to Go layouts, longest first.
// Single letters are matched only when they are not part of a word, so Go text
// such as January, Monday, and PM is left alone.
var javaToGoTimeTokens = []struct{ java, golang string }{
	{"SSSSSSSSS", "000000000"},
	{"SSSSSSSS", "00000000"},
	{"SSSSSSS", "0000000"},
	{"SSSSSS", "000000"},
	{"SSSSS", "00000"},
	{"zz:zz", "Z07:00"},
	{"SSSS", "0000"},
	{"zzzz", "Z0700"},
	{"yyyy", "2006"},
	{"MMMM", "January"},
	{"EEEE", "Monday"},
	{"SSS", "000"},
	{"ddd", "_2"},
	{"MMM", "Jan"},
	{"EEE", "Mon"},
	{"XXX", "Z07:00"},
	{"zzz", "MST"},
	{"SS", "00"},
	{"EE", "Mon"},
	{"XX", "Z0700"},
	{"HH", "15"},
	{"hh", "03"},
	{"mm", "04"},
	{"ss", "05"},
	{"yy", "06"},
	{"aa", "PM"},
	{"ZZ", "-0700"},
	{"dd", "02"},
	{"MM", "01"},
	{"d", "2"},
	{"H", "15"},
	{"h", "3"},
	{"m", "4"},
	{"s", "5"},
	{"y", "06"},
	{"a", "pm"},
	{"M", "1"},
	{"Z", "-07"},
	{"z", "MST"},
	{"E", "Mon"},
	{"S", "0"},
	{"X", "Z07"},
}

// javaToGoTimeLayouts looks up the Go layout of a Java token
var javaToGoTimeLayouts = func() map[string]string {
	m := make(map[string]string, len(javaToGoTimeTokens))
	for _, tok := range javaToGoTimeTokens {
		m[tok.java] = tok.golang
	}
	return m
}()

// javaDateTimeFormatToGolangFormat converts java date/time format into go date/time format.
// Every Java token starts with a letter and has no letter on either side, so the format is
// read a word at a time. A word that is a token, or a run of tokens like yyyyMMdd, is
// converted and any other word, like January or PM, is copied as it is. A format that
// needs no change is returned without allocating.
func javaDateTimeFormatToGolangFormat(format string) string {
	var buf [64]byte
	b := buf[:0]
	for i := 0; i < len(format); {
		c := format[i]
		if c == '\'' {
			b, i = appendJavaQuoted(b, format, i)
			continue
		}
		if !isASCIILetter(c) {
			b = append(b, c)
			i++
			continue
		}

		end := i + 1
		for end < len(format) && isASCIILetter(format[end]) {
			end++
		}

		// A compact time can run directly into the zone, e.g. HHmmsszz:zz.
		if end-i > 2 && strings.HasPrefix(format[end-2:], "zz:zz") &&
			(end+3 == len(format) || !isASCIILetter(format[end+3])) {
			prefix := appendJavaWord(b, format, i, end-2)
			if string(prefix[len(b):]) != format[i:end-2] {
				b = append(prefix, "Z07:00"...)
				i = end + 3
				continue
			}
		}

		// zz:zz is the one token with a separator in it
		if strings.HasPrefix(format[i:], "zz:zz") && (i+5 == len(format) || !isASCIILetter(format[i+5])) {
			b = append(b, "Z07:00"...)
			i += 5
			continue
		}

		b = appendJavaWord(b, format, i, end)
		i = end
	}

	// Comparing does not allocate, so a format that did not change is returned as it is
	if string(b) == format {
		return format
	}
	return string(b)
}

// appendJavaWord appends the Go layout of the word format[start:end]. The word is a single
// token, or a run of tokens written without a separator, such as yyyyMMdd or HHmmss, where at
// least one token repeats its letter so words like day and May stay as they are. Any other
// word is copied.
func appendJavaWord(b []byte, format string, start, end int) []byte {
	word := format[start:end]

	// Go reads zeros as a fraction only after a period or a comma, so a single S anywhere
	// else is text, as in São
	if word[0] == 'S' && (len(word) == 1 || word[1] != 'S') &&
		(start == 0 || (format[start-1] != '.' && format[start-1] != ',')) {
		return append(b, word...)
	}

	if layout, ok := javaToGoTimeLayouts[word]; ok {
		// Z07:00 and Z0700 are already Go layouts. A Java Z is an offset.
		if word == "Z" && strings.HasPrefix(format[end:], "07") {
			return append(b, word...)
		}
		return append(b, layout...)
	}

	mark := len(b)
	repeated := false
	for i := 0; i < len(word); {
		// ISO 8601 puts a T between the date and the time, often left unquoted
		if word[i] == 'T' && i > 0 && word[i-1] == 'd' && i+1 < len(word) && (word[i+1] == 'H' || word[i+1] == 'h') {
			b = append(b, 'T')
			i++
			continue
		}

		next := i + 1
		for next < len(word) && word[next] == word[i] {
			next++
		}
		layout, ok := javaToGoTimeLayouts[word[i:next]]
		if !ok {
			// Not a run of tokens, copy the word in place of what was written
			return append(b[:mark], word...)
		}
		b = append(b, layout...)
		repeated = repeated || next-i > 1
		i = next
	}
	if !repeated {
		return append(b[:mark], word...)
	}
	return b
}

// appendJavaQuoted copies a Java quoted literal. Two apostrophes in a row are one apostrophe.
// i points at the opening quote. The returned index is the first uncopied byte.
func appendJavaQuoted(b []byte, format string, i int) ([]byte, int) {
	if i+1 < len(format) && format[i+1] == '\'' {
		return append(b, '\''), i + 2
	}
	i++
	for i < len(format) {
		if format[i] == '\'' {
			if i+1 < len(format) && format[i+1] == '\'' {
				b = append(b, '\'')
				i += 2
				continue
			}
			return b, i + 1
		}
		b = append(b, format[i])
		i++
	}
	return b, i
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// unpaddedTimeFormat rewrites zero-padded numeric layout tokens (01, 02, 03, 04, 05)
// to the one-or-two-digit forms (1, 2, 3, 4, 5). A token is rewritten only when a
// separator keeps it from touching neighboring digits, so compact layouts such as
// 20060102 stay unchanged.
func unpaddedTimeFormat(format string) (string, bool) {
	var b strings.Builder
	b.Grow(len(format))
	changed := false
	for i := 0; i < len(format); {
		if i+2 <= len(format) && separatedZeroPad(format, i) {
			b.WriteByte(format[i+1])
			changed = true
			i += 2
			continue
		}
		b.WriteByte(format[i])
		i++
	}
	if !changed {
		return "", false
	}
	return b.String(), true
}

// separatedZeroPad reports whether format[i:i+2] is 01, 02, 03, 04, or 05
// and is not glued to another digit.
func separatedZeroPad(format string, i int) bool {
	if format[i] != '0' {
		return false
	}
	switch format[i+1] {
	case '1', '2', '3', '4', '5':
	default:
		return false
	}
	if i > 0 && isASCIIDigit(format[i-1]) {
		return false
	}
	if i+2 < len(format) && isASCIIDigit(format[i+2]) {
		return false
	}
	return true
}

func isASCIIDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

// clockOnSafeDay keeps the clock of t. A clock-only layout parses as year 0, and
// UnixNano of that year does not fit in an int64, so the value wraps and the clock
// comes back shifted. Move those times onto 2000-01-01. A time UnixNano can already
// represent is left as it is.
func clockOnSafeDay(t time.Time) time.Time {
	if y := t.Year(); y >= 1678 && y <= 2261 {
		return t
	}
	return time.Date(2000, 1, 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
}

func addDateTimeLookup() {
	AddFuncLookup("date", Info{
		Display:     "Date",
		Category:    "datetime",
		Description: "Representation of a specific day, month, and year, often used for chronological reference",
		Example:     "2006-01-02T15:04:05Z07:00",
		Output:      "string",
		Aliases: []string{
			"date string", "calendar date", "datetime", "timestamp", "chronological reference",
		},
		Keywords: []string{
			"time", "day", "month", "year", "format", "rfc3339", "iso8601", "utc",
		},
		Params: []Param{
			{
				Field:       "format",
				Display:     "Format",
				Type:        "string",
				Default:     "RFC3339",
				Options:     []string{"ANSIC", "UnixDate", "RubyDate", "RFC822", "RFC822Z", "RFC850", "RFC1123", "RFC1123Z", "RFC3339", "RFC3339Nano"},
				Description: "Date time string format output. You may also use golang time format or java time format",
			},
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			format, err := info.GetString(m, "format")
			if err != nil {
				return nil, err
			}

			switch format {
			case "ANSIC":
				return f.Date().Format(time.ANSIC), nil
			case "UnixDate":
				return f.Date().Format(time.UnixDate), nil
			case "RubyDate":
				return f.Date().Format(time.RubyDate), nil
			case "RFC822":
				return f.Date().Format(time.RFC822), nil
			case "RFC822Z":
				return f.Date().Format(time.RFC822Z), nil
			case "RFC850":
				return f.Date().Format(time.RFC850), nil
			case "RFC1123":
				return f.Date().Format(time.RFC1123), nil
			case "RFC1123Z":
				return f.Date().Format(time.RFC1123Z), nil
			case "RFC3339":
				return f.Date().Format(time.RFC3339), nil
			case "RFC3339Nano":
				return f.Date().Format(time.RFC3339Nano), nil
			default:
				if format == "" {
					return f.Date().Format(time.RFC3339), nil
				}

				return f.Date().Format(javaDateTimeFormatToGolangFormat(format)), nil
			}
		},
	})

	AddFuncLookup("daterange", Info{
		Display:     "Date Range",
		Category:    "datetime",
		Description: "Random date between two ranges",
		Example:     "1995-06-15T14:30:00Z",
		Output:      "string",
		Aliases: []string{
			"date interval", "date span", "date window", "between dates", "bounded period",
		},
		Keywords: []string{
			"daterange", "range", "between", "date", "time", "random", "bounds", "limits", "window",
		},
		Params: []Param{
			{
				Field:       "startdate",
				Display:     "Start Date",
				Type:        "string",
				Default:     "1970-01-01",
				Description: "Start date time string",
			},
			{
				Field:       "enddate",
				Display:     "End Date",
				Type:        "string",
				Default:     time.Now().Format("2006-01-02"),
				Description: "End date time string",
			},
			{
				Field:       "format",
				Display:     "Format",
				Type:        "string",
				Default:     "yyyy-MM-dd",
				Description: "Date time string format",
			},
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			format, err := info.GetString(m, "format")
			if err != nil {
				return nil, err
			}
			format = javaDateTimeFormatToGolangFormat(format)

			startdate, err := info.GetString(m, "startdate")
			if err != nil {
				return nil, err
			}
			startDateTime, err := time.Parse(format, startdate)
			if err != nil {
				return nil, err
			}

			enddate, err := info.GetString(m, "enddate")
			if err != nil {
				return nil, err
			}
			endDateTime, err := time.Parse(format, enddate)
			if err != nil {
				return nil, err
			}

			return f.DateRange(startDateTime, endDateTime).Format(format), nil
		},
	})

	AddFuncLookup("pastdate", Info{
		Display:     "PastDate",
		Category:    "datetime",
		Description: "Date that has occurred before the current moment in time",
		Example:     "2007-01-24 13:00:35.820738079 +0000 UTC",
		Output:      "time",
		Aliases: []string{
			"past date", "historical date", "previous date", "earlier date", "prior time",
		},
		Keywords: []string{
			"date", "time", "occurred", "elapsed", "gone", "expired", "finished", "completed",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return pastDate(f), nil },
	})

	AddFuncLookup("futuredate", Info{
		Display:     "FutureDate",
		Category:    "datetime",
		Description: "Date that has occurred after the current moment in time",
		Example:     "2107-01-24 13:00:35.820738079 +0000 UTC",
		Output:      "time",
		Aliases: []string{
			"future date", "upcoming date", "next date", "scheduled date", "later time",
		},
		Keywords: []string{
			"future", "date", "time", "forthcoming", "prospective", "anticipated", "scheduled",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return futureDate(f), nil },
	})

	AddFuncLookup("nanosecond", Info{
		Display:     "Nanosecond",
		Category:    "datetime",
		Description: "Unit of time equal to one billionth (10^-9) of a second",
		Example:     "196446360",
		Output:      "int",
		Aliases: []string{
			"nano", "ns value", "tiny time", "ultra precision", "fractional second",
		},
		Keywords: []string{
			"time", "unit", "second", "billionth", "ultra", "high", "resolution",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return nanoSecond(f), nil },
	})

	AddFuncLookup("second", Info{
		Display:     "Second",
		Category:    "datetime",
		Description: "Unit of time equal to 1/60th of a minute",
		Example:     "43",
		Output:      "int",
		Aliases: []string{
			"second value", "sec unit", "time second", "sixtieth minute", "time slice",
		},
		Keywords: []string{
			"time", "unit", "minute", "sixtieth", "duration", "interval", "sixty",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return second(f), nil },
	})

	AddFuncLookup("minute", Info{
		Display:     "Minute",
		Category:    "datetime",
		Description: "Unit of time equal to 60 seconds",
		Example:     "34",
		Output:      "int",
		Aliases: []string{
			"minute value", "time minute", "sixty seconds", "short period", "clock minute",
		},
		Keywords: []string{
			"time", "unit", "60", "seconds", "duration", "interval", "sixtieth", "hour",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return minute(f), nil },
	})

	AddFuncLookup("hour", Info{
		Display:     "Hour",
		Category:    "datetime",
		Description: "Unit of time equal to 60 minutes",
		Example:     "8",
		Output:      "int",
		Aliases: []string{
			"hour value", "time hour", "sixty minutes", "clock hour", "time period",
		},
		Keywords: []string{
			"time", "unit", "60", "minutes", "duration", "interval", "day",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return hour(f), nil },
	})

	AddFuncLookup("day", Info{
		Display:     "Day",
		Category:    "datetime",
		Description: "24-hour period equivalent to one rotation of Earth on its axis",
		Example:     "12",
		Output:      "int",
		Aliases: []string{
			"calendar day", "day value", "earth rotation", "daily unit", "full day",
		},
		Keywords: []string{
			"time", "unit", "axis", "24-hour", "calendar", "sunrise", "sunset",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return day(f), nil },
	})

	AddFuncLookup("weekday", Info{
		Display:     "Weekday",
		Category:    "datetime",
		Description: "Name of a day of the week, Monday to Sunday",
		Example:     "Friday",
		Output:      "string",
		Aliases: []string{
			"weekday name", "day of the week", "day name", "monday to sunday", "weekday label",
		},
		Keywords: []string{
			"day", "week", "calendar", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return weekDay(f), nil },
	})

	AddFuncLookup("month", Info{
		Display:     "Month",
		Category:    "datetime",
		Description: "Division of the year, typically 30 or 31 days long",
		Example:     "1",
		Output:      "int",
		Aliases: []string{
			"calendar month", "month value", "monthly unit", "date month", "time month",
		},
		Keywords: []string{
			"year", "time", "30", "31", "days", "calendar", "period",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return month(f), nil },
	})

	AddFuncLookup("monthstring", Info{
		Display:     "Month String",
		Category:    "datetime",
		Description: "String representation of a month name",
		Example:     "September",
		Output:      "string",
		Aliases: []string{
			"month name", "calendar month name", "full month", "month label", "month string",
		},
		Keywords: []string{
			"month", "string", "time", "representation", "january", "september", "december",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return monthString(f), nil },
	})

	AddFuncLookup("year", Info{
		Display:     "Year",
		Category:    "datetime",
		Description: "Period of 365 days, the time Earth takes to orbit the Sun",
		Example:     "1900",
		Output:      "int",
		Aliases: []string{
			"calendar year", "annual period", "orbit year", "year value", "fiscal year",
		},
		Keywords: []string{
			"time", "365", "days", "leap", "calendar", "decade", "century",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return year(f), nil },
	})

	AddFuncLookup("timezone", Info{
		Display:     "Timezone",
		Category:    "datetime",
		Description: "Region where the same standard time is used, based on longitudinal divisions of the Earth",
		Example:     "Kaliningrad Standard Time",
		Output:      "string",
		Aliases: []string{
			"time zone", "tz name", "standard time zone", "geographic zone", "regional time",
		},
		Keywords: []string{
			"time", "earth", "utc", "gmt", "pst", "est", "cst", "mst", "dst",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return timeZone(f), nil },
	})

	AddFuncLookup("timezoneabv", Info{
		Display:     "Timezone Abbreviation",
		Category:    "datetime",
		Description: "Abbreviated 3-letter word of a timezone",
		Example:     "KST",
		Output:      "string",
		Aliases: []string{
			"timezone abbr", "tz short code", "abbreviated zone", "short tz name", "zone abbreviation",
		},
		Keywords: []string{
			"time", "3-letter", "kst", "pst", "est", "gmt", "utc",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return timeZoneAbv(f), nil },
	})

	AddFuncLookup("timezonefull", Info{
		Display:     "Timezone Full",
		Category:    "datetime",
		Description: "Full name of a timezone",
		Example:     "(UTC+03:00) Kaliningrad, Minsk",
		Output:      "string",
		Aliases: []string{
			"timezone full", "full tz name", "complete zone name", "long tz name", "detailed zone",
		},
		Keywords: []string{
			"timezone", "full", "time", "standard", "format", "display", "utc", "gmt",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return timeZoneFull(f), nil },
	})

	AddFuncLookup("timezoneoffset", Info{
		Display:     "Timezone Offset",
		Category:    "datetime",
		Description: "The difference in hours from Coordinated Universal Time (UTC) for a specific region",
		Example:     "-5",
		Output:      "float32",
		Aliases: []string{
			"utc offset", "gmt offset", "tz shift", "time difference", "offset value",
		},
		Keywords: []string{
			"timezone", "offset", "utc", "gmt", "plus", "minus", "east", "west",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return timeZoneOffset(f), nil },
	})

	AddFuncLookup("timezoneregion", Info{
		Display:     "Timezone Region",
		Category:    "datetime",
		Description: "Geographic area sharing the same standard time",
		Example:     "America/Alaska",
		Output:      "string",
		Aliases: []string{
			"region zone", "geo time region", "tz area", "regional timezone", "country zone",
		},
		Keywords: []string{
			"timezone", "time", "america", "europe", "asia", "africa", "australia", "continent", "city",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) { return timeZoneRegion(f), nil },
	})

	AddFuncLookup("time", Info{
		Display:     "Time",
		Category:    "datetime",
		Description: "Random time string in the specified format",
		Example:     "14:30:25",
		Output:      "string",
		Aliases: []string{
			"time string", "clock time", "time format", "time value", "hour minute second",
		},
		Keywords: []string{
			"clock", "hour", "minute", "second", "format", "24-hour", "12-hour", "am", "pm",
		},
		Params: []Param{
			{
				Field:       "format",
				Display:     "Format",
				Type:        "string",
				Default:     "HH:mm:ss",
				Options:     []string{"HH:mm:ss", "HH:mm", "hh:mm:ss a", "hh:mm a", "H:mm", "h:mm a"},
				Description: "Time format string. Supports Java time format patterns or Go time format patterns",
			},
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			format, err := info.GetString(m, "format")
			if err != nil {
				return nil, err
			}

			// Convert java format to golang format
			golangFormat := javaDateTimeFormatToGolangFormat(format)

			// Create a time with today's date but random time
			t := time.Date(2000, 1, 1, hour(f), minute(f), second(f), nanoSecond(f), time.UTC)

			return t.Format(golangFormat), nil
		},
	})

	AddFuncLookup("timerange", Info{
		Display:     "Time Range",
		Category:    "datetime",
		Description: "Random time string between start and end times",
		Example:     "10:15:30",
		Output:      "string",
		Aliases: []string{
			"time interval", "time span", "time window", "between times", "bounded time",
		},
		Keywords: []string{
			"timerange", "range", "between", "time", "start", "end", "bounds", "limits", "window",
		},
		Params: []Param{
			{
				Field:       "starttime",
				Display:     "Start Time",
				Type:        "string",
				Default:     "00:00:00",
				Description: "Start time string in the specified format",
			},
			{
				Field:       "endtime",
				Display:     "End Time",
				Type:        "string",
				Default:     "23:59:59",
				Description: "End time string in the specified format",
			},
			{
				Field:       "format",
				Display:     "Format",
				Type:        "string",
				Default:     "HH:mm:ss",
				Options:     []string{"HH:mm:ss", "HH:mm", "hh:mm:ss a", "hh:mm a", "H:mm", "h:mm a"},
				Description: "Time format string. Supports Java time format patterns or Go time format patterns",
			},
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			format, err := info.GetString(m, "format")
			if err != nil {
				return nil, err
			}

			startTime, err := info.GetString(m, "starttime")
			if err != nil {
				return nil, err
			}

			endTime, err := info.GetString(m, "endtime")
			if err != nil {
				return nil, err
			}

			// Convert java format to golang format
			golangFormat := javaDateTimeFormatToGolangFormat(format)

			// Parse start and end times
			start, err := time.Parse(golangFormat, startTime)
			if err != nil {
				// If parsing fails, use a default start time
				start = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
			}

			end, err := time.Parse(golangFormat, endTime)
			if err != nil {
				// If parsing fails, use a default end time
				end = time.Date(2000, 1, 1, 23, 59, 59, 999999999, time.UTC)
			}

			// Generate random time between start and end
			start = clockOnSafeDay(start)
			end = clockOnSafeDay(end)
			startNano := start.UnixNano()
			endNano := end.UnixNano()

			randomNano := randInt64Range(f, startNano, endNano)
			randomTime := time.Unix(0, randomNano).UTC()

			return randomTime.Format(golangFormat), nil
		},
	})

}
