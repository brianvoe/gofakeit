package gofakeit

import (
	"encoding"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"unicode"

	"github.com/brianvoe/gofakeit/v7/data"
)

const lowerStr = "abcdefghijklmnopqrstuvwxyz"
const upperStr = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
const numericStr = "0123456789"
const specialStr = "@#$%&?|!(){}<>=*+-_:;,."
const specialSafeStr = "!@.-_*" // https://github.com/1Password/spg/pull/22
const spaceStr = " "
const allStr = lowerStr + upperStr + numericStr + specialStr + spaceStr
const vowels = "aeiou"
const hashtag = '#'
const questionmark = '?'
const dash = '-'
const base58 = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
const nanoBase32 = "13456789abcdefghijkmnopqrstuwxyz"
const minUint = 0
const maxUint = ^uint(0)
const minInt = -maxInt - 1
const maxInt = int(^uint(0) >> 1)
const is32bit = ^uint(0)>>32 == 0

// Check if in lib
func dataCheck(dataVal []string) bool {
	var checkOk bool

	if len(dataVal) == 2 {
		_, checkOk = data.Data[dataVal[0]]
		if checkOk {
			_, checkOk = data.Data[dataVal[0]][dataVal[1]]
		}
	}

	return checkOk
}

// Get Random Value
func getRandValue(f *Faker, dataVal []string) string {
	if !dataCheck(dataVal) {
		return ""
	}
	return data.Data[dataVal[0]][dataVal[1]][f.IntN(len(data.Data[dataVal[0]][dataVal[1]]))]
}

// Replace # with numbers
func replaceWithNumbers(f *Faker, str string) string {
	if str == "" {
		return str
	}
	bytestr := []byte(str)
	for i := range bytestr {
		if bytestr[i] == hashtag {
			bytestr[i] = byte(randDigit(f))
		}
	}
	if str[0] == hashtag && bytestr[0] == '0' {
		bytestr[0] = byte(f.IntN(9)+1) + '0'
	}

	return string(bytestr)
}

// Replace ? with ASCII lowercase letters
func replaceWithLetters(f *Faker, str string) string {
	if str == "" {
		return str
	}
	bytestr := []byte(str)
	for i := range bytestr {
		if bytestr[i] == questionmark {
			bytestr[i] = byte(randLetter(f))
		}
	}

	return string(bytestr)
}

// Replace ? with ASCII lowercase letters between a and f
func replaceWithHexLetters(f *Faker, str string) string {
	if str == "" {
		return str
	}
	bytestr := []byte(str)
	for i := range bytestr {
		if bytestr[i] == questionmark {
			bytestr[i] = byte(randHexLetter(f))
		}
	}

	return string(bytestr)
}

// Generate random lowercase ASCII letter
// replaceWithNumbersAndLetters is replaceWithNumbers then replaceWithLetters,
// with one copy of str and no copy when str has no # or ?.
func replaceWithNumbersAndLetters(f *Faker, str string) string {
	start := 0
	for start < len(str) && str[start] != hashtag && str[start] != questionmark {
		start++
	}
	if start == len(str) {
		return str
	}
	bytestr := []byte(str)
	for i := start; i < len(bytestr); i++ {
		if bytestr[i] == hashtag {
			bytestr[i] = byte(randDigit(f))
		}
	}
	if str[0] == hashtag && bytestr[0] == '0' {
		bytestr[0] = byte(f.IntN(9)+1) + '0'
	}
	for i := start; i < len(bytestr); i++ {
		if bytestr[i] == questionmark {
			bytestr[i] = byte(randLetter(f))
		}
	}

	return string(bytestr)
}

func randLetter(f *Faker) rune {
	allLetters := upperStr + lowerStr
	return rune(allLetters[f.IntN(len(allLetters))])
}

func randCharacter(f *Faker, s string) string {
	// Clear the sign bit so the modulo is always a valid index.
	return string(s[f.Uint64()&^(1<<63)%uint64(len(s))])
}

// Generate random lowercase ASCII letter between a and f
func randHexLetter(f *Faker) rune {
	return rune(byte(f.IntN(6)) + 'a')
}

// Generate random ASCII digit
func randDigit(f *Faker) rune {
	return rune(byte(f.IntN(10)) + '0')
}

// Generate random integer between min and max
func randIntRange(f *Faker, min, max int) int {
	if min == max {
		return min
	}

	if min > max {
		min, max = max, min // Swap if min is greater than max
	}

	// Compute the span as uint so ranges wider than maxInt do not overflow.
	span := uint(max) - uint(min)
	if span == maxUint {
		return int(f.Uint())
	}
	return int(f.UintN(span+1)) + min
}

// Generate random uint between min and max
func randUintRange(f *Faker, min, max uint) uint {
	if min == max {
		return min // Immediate return if range is zero
	}

	if min > max {
		min, max = max, min // Swap if min is greater than max
	}

	// Full range: max-min+1 would wrap to 0.
	if max-min == maxUint {
		return f.Uint()
	}

	// Use f.UintN to generate a random number in [0, rangeSize) and shift it into [min, max].
	return f.UintN(max-min+1) + min
}

// Generate random int64 between min and max
func randInt64Range(f *Faker, min, max int64) int64 {
	if min == max {
		return min
	}

	if min > max {
		min, max = max, min // Swap if min is greater than max
	}

	// Compute the span as uint64 so ranges wider than maxInt64 do not overflow.
	span := uint64(max) - uint64(min)
	if span == math.MaxUint64 {
		return int64(f.Uint64())
	}
	return int64(uint64NFunc(f, span+1)) + min
}

// Generate random uint64 between min and max
func randUint64Range(f *Faker, min, max uint64) uint64 {
	if min == max {
		return min // Immediate return if range is zero
	}

	if min > max {
		min, max = max, min // Swap if min is greater than max
	}

	// Full range: max-min+1 would wrap to 0.
	if max-min == math.MaxUint64 {
		return f.Uint64()
	}

	// Use uint64NFunc to generate a random number in [0, rangeSize) and shift it into [min, max].
	return uint64NFunc(f, max-min+1) + min
}

func toFixed(num float64, precision int) float64 {
	output := math.Pow(10, float64(precision))
	return float64(math.Floor(num*output)) / output
}

func equalSliceString(a, b []string) bool {
	sizeA, sizeB := len(a), len(b)
	if sizeA != sizeB {
		return false
	}

	for i, va := range a {
		vb := b[i]

		if va != vb {
			return false
		}
	}
	return true
}

func equalSliceInt(a, b []int) bool {
	sizeA, sizeB := len(a), len(b)
	if sizeA != sizeB {
		return false
	}

	for i, va := range a {
		vb := b[i]

		if va != vb {
			return false
		}
	}
	return true
}

func equalSliceInterface(a, b []any) bool {
	sizeA, sizeB := len(a), len(b)
	if sizeA != sizeB {
		return false
	}

	for i, va := range a {
		if !reflect.DeepEqual(va, b[i]) {
			return false
		}
	}
	return true
}

func stringInSlice(a string, list []string) bool {
	return slices.Contains(list, a)
}

func anyToString(a any) string {
	if a == nil {
		return ""
	}

	// If it's a slice of bytes or struct, unmarshal it into an interface
	if bytes, ok := a.([]byte); ok {
		return string(bytes)
	}

	// An error is written as its message and a type with its own text form, like time.Time, as that
	// text. As json they would be written as {} and with quotes around it.
	if value, err := fieldValue(a); err == nil {
		a = value
	}

	// If it's a struct, a pointer to one, a map, or a slice, convert to JSON
	switch reflect.TypeOf(a).Kind() {
	case reflect.Struct, reflect.Pointer, reflect.Map, reflect.Slice:
		b, err := json.Marshal(a)
		if err == nil {
			return string(b)
		}
	}

	return fmt.Sprintf("%v", a)
}

// Title returns a copy of the string s with all Unicode letters that begin words
// mapped to their Unicode title case
func title(s string) string {
	// isSeparator reports whether the rune could mark a word boundary
	isSeparator := func(r rune) bool {
		// ASCII alphanumerics and underscore are not separators
		if r <= 0x7F {
			switch {
			case '0' <= r && r <= '9':
				return false
			case 'a' <= r && r <= 'z':
				return false
			case 'A' <= r && r <= 'Z':
				return false
			case r == '_':
				return false
			}
			return true
		}

		// Letters and digits are not separators
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}

		// Otherwise, all we can do for now is treat spaces as separators.
		return unicode.IsSpace(r)
	}

	prev := ' '
	return strings.Map(
		func(r rune) rune {
			if isSeparator(prev) {
				prev = r
				return unicode.ToTitle(r)
			}
			prev = r
			return r
		},
		s)
}

// fieldValue turns a field value that the json, csv and xml encoders do not write well into its text.
// An error is its message, the encoders would write the struct behind it as {}, and a value with
// a MarshalText method, like the time.Time of pastdate, is that text. Anything else, a nil pointer
// too, comes back as it is.
func fieldValue(value any) (any, error) {
	if v := reflect.ValueOf(value); v.Kind() == reflect.Pointer && v.IsNil() {
		return value, nil
	}

	switch val := value.(type) {
	case error:
		return val.Error(), nil
	case encoding.TextMarshaler:
		text, err := val.MarshalText()
		if err != nil {
			return nil, err
		}
		return string(text), nil
	}

	return value, nil
}

func funcLookupSplit(str string) ([]string, error) {
	out := []string{}
	for str != "" {
		// An array can come after spaces, like the second value in "2, [6,20]"
		str = strings.TrimLeftFunc(str, unicode.IsSpace)

		if strings.HasPrefix(str, "[") {
			startIndex := strings.Index(str, "[")
			endIndex := strings.Index(str, "]")
			if endIndex == -1 {
				return nil, fmt.Errorf("invalid lookup split missing ending ] bracket")
			}

			val := str[(startIndex) : endIndex+1]
			out = append(out, strings.TrimSpace(val))
			str = strings.Replace(str, val, "", 1)

			// Trim off comma if it has it, spaces can come before it
			str = strings.TrimLeftFunc(str, unicode.IsSpace)
			if strings.HasPrefix(str, ",") {
				str = strings.Replace(str, ",", "", 1)
			}
		} else {
			strSplit := strings.SplitN(str, ",", 2)
			strSplitLen := len(strSplit)
			if strSplitLen >= 1 {
				out = append(out, strings.TrimSpace(strSplit[0]))
			}
			if strSplitLen >= 2 {
				str = strSplit[1]
			} else {
				str = ""
			}
		}
	}

	return out, nil
}

// Used for parsing the tag in a struct
func parseNameAndParamsFromTag(tag string) (string, string) {
	// Trim the curly on the beginning and end
	tag = strings.TrimLeft(tag, "{")
	tag = strings.TrimRight(tag, "}")
	// Check if has params separated by :
	fNameSplit := strings.SplitN(tag, ":", 2)
	fName := ""
	fParams := ""
	if len(fNameSplit) >= 1 {
		fName = fNameSplit[0]
	}
	if len(fNameSplit) >= 2 {
		fParams = fNameSplit[1]
	}
	return fName, fParams
}

// Used for parsing map params
func parseMapParams(info *Info, fParams string) (*MapParams, error) {
	// Get parameters, make sure params and the split both have values
	mapParams := NewMapParams()
	paramsLen := len(info.Params)

	// If just one param and its a string simply just pass it
	if paramsLen == 1 && info.Params[0].Type == "string" {
		mapParams.Add(info.Params[0].Field, fParams)
	} else if paramsLen > 0 && fParams != "" {
		splitVals, err := funcLookupSplit(fParams)
		if err != nil {
			return nil, err
		}
		mapParams, err = addSplitValsToMapParams(splitVals, info, mapParams)
		if err != nil {
			return nil, err
		}
	}

	// If mapParams doesnt have a size then return nil
	if mapParams.Size() == 0 {
		return nil, nil
	}

	return mapParams, nil
}

// Used for splitting the values
func addSplitValsToMapParams(splitVals []string, info *Info, mapParams *MapParams) (*MapParams, error) {
	for ii := range splitVals {
		if len(info.Params)-1 >= ii {
			if strings.HasPrefix(splitVals[ii], "[") {
				lookupSplits, err := funcLookupSplit(strings.TrimRight(strings.TrimLeft(splitVals[ii], "["), "]"))
				if err != nil {
					return nil, err
				}

				for _, v := range lookupSplits {
					mapParams.Add(info.Params[ii].Field, v)
				}
			} else {
				mapParams.Add(info.Params[ii].Field, splitVals[ii])
			}
		}
	}
	return mapParams, nil
}
