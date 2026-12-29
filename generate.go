package gofakeit

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp/syntax"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Generate fake information from given string.
// Replaceable values should be within {}
//
// Functions
// Ex: {firstname} - billy
// Ex: {sentence:3} - Record river mind.
// Ex: {number:1,10} - 4
// Ex: {uuid} - 590c1440-9888-45b0-bd51-a817ee07c3f2
//
// Letters/Numbers
// Ex: ### - 481 - random numbers
// Ex: ??? - fda - random letters
//
// For a complete list of runnable functions use FuncsLookup
func Generate(dataVal string) (string, error) { return generate(GlobalFaker, dataVal) }

// Generate fake information from given string.
// Replaceable values should be within {}
//
// Functions
// Ex: {firstname} - billy
// Ex: {sentence:3} - Record river mind.
// Ex: {number:1,10} - 4
// Ex: {uuid} - 590c1440-9888-45b0-bd51-a817ee07c3f2
//
// Letters/Numbers
// Ex: ### - 481 - random numbers
// Ex: ??? - fda - random letters
//
// For a complete list of runnable functions use FuncsLookup
func (f *Faker) Generate(dataVal string) (string, error) { return generate(f, dataVal) }

func generate(f *Faker, dataVal string) (string, error) {
	// Replace # with numbers and ? with letters
	dataVal = restoreRegexParams(replaceWithNumbersAndLetters(f, dataVal), dataVal)

	return generateFuncs(f, dataVal)
}

// generateFuncs replaces the functions within {} and leaves any # and ? as they are
func generateFuncs(f *Faker, dataVal string) (string, error) {
	// Check if string has any replaceable values
	if !strings.Contains(dataVal, "{") {
		return dataVal, nil
	}

	var result strings.Builder
	result.Grow(len(dataVal) * 2) // Pre-allocate with estimate

	i := 0
	for i < len(dataVal) {
		// Find next opening brace
		start := strings.IndexByte(dataVal[i:], '{')
		if start == -1 {
			// No more replacements, append rest and break
			result.WriteString(dataVal[i:])
			break
		}
		start += i

		// Append everything before the brace
		result.WriteString(dataVal[i:start])

		end := closingBrace(dataVal, start)
		if end == -1 {
			// No closing brace, append rest and break
			result.WriteString(dataVal[start:])
			break
		}

		// Extract function name and params
		fParts := dataVal[start+1 : end]
		fName, fParams, _ := strings.Cut(fParts, ":")

		// Check if it's a replaceable lookup function
		if info := GetFuncLookup(fName); info != nil {
			// Get parameters
			var mapParams *MapParams
			paramsLen := len(info.Params)

			if paramsLen > 0 && fParams != "" {
				mapParams = NewMapParams()
				// If just one param and its a string simply just pass it
				if paramsLen == 1 && info.Params[0].Type == "string" {
					mapParams.Add(info.Params[0].Field, fParams)
				} else {
					splitVals, err := funcLookupSplit(fParams)
					if err != nil {
						return "", err
					}
					mapParams, err = addSplitValsToMapParams(splitVals, info, mapParams)
					if err != nil {
						return "", err
					}
				}
				if mapParams.Size() == 0 {
					mapParams = nil
				}
			}

			// Call function
			fValue, err := info.Generate(f, mapParams, info)
			if err != nil {
				return "", err
			}

			// Write the generated value
			if s, ok := fValue.(string); ok {
				result.WriteString(s)
			} else if reflect.ValueOf(fValue).Kind() == reflect.Pointer {
				// %v writes the pointers inside a struct, like the job of a person, as memory addresses
				result.WriteString(anyToString(fValue))
			} else {
				result.WriteString(fmt.Sprintf("%v", fValue))
			}
			i = end + 1
		} else {
			// Not a valid function, keep the braces
			result.WriteString(dataVal[start : end+1])
			i = end + 1
		}
	}

	return result.String(), nil
}

// closingBrace returns the index of the brace that closes the one at start (handles nested
// brackets), or -1 if there is none
func closingBrace(str string, start int) int {
	depth := 0
	for i := start; i < len(str); i++ {
		switch str[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// restoreRegexParams puts back the # and ? of every {regex:...} in the original string, they are
// part of the pattern. Replacing them doesn't change the length, so the positions still match.
func restoreRegexParams(replaced, original string) string {
	const prefix = "{regex:"
	if replaced == original || !strings.Contains(original, prefix) {
		return replaced
	}

	var result strings.Builder
	result.Grow(len(original))
	last := 0
	for {
		start := strings.Index(original[last:], prefix)
		if start == -1 {
			break
		}
		start += last
		end := closingBrace(original, start)
		if end == -1 {
			break
		}
		result.WriteString(replaced[last:start])
		result.WriteString(original[start:end])
		last = end
	}
	result.WriteString(replaced[last:])
	return result.String()
}

// FixedWidthOptions defines values needed for csv generation
type FixedWidthOptions struct {
	RowCount int     `json:"row_count" xml:"row_count" fake:"{number:1,10}"`
	Fields   []Field `json:"fields" xml:"fields" fake:"{fields}"`
}

// FixedWidth generates an table of random data in fixed width format
// A nil FixedWidthOptions returns a randomly structured FixedWidth.
func FixedWidth(co *FixedWidthOptions) (string, error) { return fixeWidthFunc(GlobalFaker, co) }

// FixedWidth generates an table of random data in fixed width format
// A nil FixedWidthOptions returns a randomly structured FixedWidth.
func (f *Faker) FixedWidth(co *FixedWidthOptions) (string, error) { return fixeWidthFunc(f, co) }

// Function to generate a fixed width document
func fixeWidthFunc(f *Faker, co *FixedWidthOptions) (string, error) {
	// If we didn't get FixedWidthOptions, create a new random one
	if co == nil {
		co = &FixedWidthOptions{}
	}

	// Make sure you set a row count, without changing the options of the caller
	rowCount := co.RowCount
	if rowCount <= 0 {
		rowCount = f.IntN(10) + 1
	}

	// Check fields
	fields := co.Fields
	if len(fields) <= 0 {
		// Create random fields
		fields = []Field{
			{Name: "Name", Function: "{firstname} {lastname}"},
			{Name: "Email", Function: "email"},
			{Name: "Password", Function: "password", Params: MapParams{"special": {"false"}, "space": {"false"}}},
		}
	}

	columns := make([][]string, len(fields))
	hasHeader := false

	// Generate one column at a time to preserve the sequence for seeded fakers.
	for j, field := range fields {
		column := []string{field.Name}
		if field.Name != "" {
			hasHeader = true
		}

		// Get function
		funcInfo := GetFuncLookup(field.Function)
		var value any
		if field.Function == "autoincrement" {
			// Count up from 1
			for i := 1; i <= rowCount; i++ {
				column = append(column, fmt.Sprintf("%d", i))
			}
		} else if funcInfo == nil {
			// Try to run the function through generate
			for i := 0; i < rowCount; i++ {
				genStr, err := generate(f, field.Function)
				if err != nil {
					return "", err
				}

				column = append(column, genStr)
			}
		} else {
			// Generate function value
			var err error
			for i := 0; i < rowCount; i++ {
				value, err = funcInfo.Generate(f, &field.Params, funcInfo)
				if err != nil {
					return "", err
				}

				s, ok := value.(string)
				if !ok {
					s = anyToString(value)
				}
				column = append(column, s)
			}
		}

		columns[j] = column
	}

	var result strings.Builder

	// Calculate column widths
	colWidths := make([]int, len(columns))
	for i, column := range columns {
		for _, value := range column {
			width := len(value) + 5
			if width > colWidths[i] {
				colWidths[i] = width
			}
		}
	}

	// Reuse a row buffer so we can trim trailing spaces even when the last fields are empty.
	var row bytes.Buffer
	for i := 0; i <= rowCount; i++ {
		if !hasHeader && i == 0 {
			continue
		}

		row.Reset()
		for j, column := range columns {
			value := column[i]
			row.WriteString(value)
			if j < len(columns)-1 {
				// Match fmt's field width, which counts runes rather than bytes.
				row.WriteString(strings.Repeat(" ", colWidths[j]-utf8.RuneCountInString(value)))
			}
		}
		result.Write(bytes.TrimRight(row.Bytes(), " "))
		if i < rowCount {
			result.WriteByte('\n')
		}
	}

	return result.String(), nil
}

// Regex will generate a string based upon a RE2 syntax
func Regex(regexStr string) string { return regex(GlobalFaker, regexStr) }

// Regex will generate a string based upon a RE2 syntax
func (f *Faker) Regex(regexStr string) string { return regex(f, regexStr) }

func regex(f *Faker, regexStr string) (gen string) {
	re, err := syntax.Parse(regexStr, syntax.Perl)
	if err != nil {
		return "Could not parse regex string"
	}

	// Panic catch
	defer func() {
		if r := recover(); r != nil {
			gen = fmt.Sprint(r)
			return

		}
	}()

	// The limit has to hold the shortest match, a{1000} is 1000 characters from 7 of the pattern
	limit := max(len(regexStr)*100, regexReserve(re))
	return regexGenerate(f, re, limit)
}

// regexReserve is the number of bytes to keep free for the shortest match of re.
// It counts the bytes regexGenerate can write for each character, so [0-9]{500} needs 500 bytes, not 4 for each
// character, which made an alternation drop choices that fit (#444).
func regexReserve(re *syntax.Regexp) int {
	switch re.Op {
	case syntax.OpLiteral:
		// regexGenerate writes the runes as they are
		return len(string(re.Rune))
	case syntax.OpCharClass:
		if len(re.Rune) == 0 {
			return 0
		}
		// The ranges are sorted, so the last one holds the longest rune
		end := re.Rune[len(re.Rune)-1]
		if end == unicode.MaxRune {
			// Only classes with a match in allStr are guaranteed to use one byte.
			for _, c := range allStr {
				if regexClassContains(re.Rune, c) {
					return 1
				}
			}
		}
		if n := utf8.RuneLen(end); n > 0 {
			return n
		}
		return utf8.UTFMax
	case syntax.OpAnyCharNotNL, syntax.OpAnyChar:
		// regexGenerate picks from allStr
		return 1
	case syntax.OpCapture, syntax.OpPlus:
		return regexReserve(re.Sub[0])
	case syntax.OpRepeat:
		return re.Min * regexReserve(re.Sub[0])
	case syntax.OpConcat:
		sum := 0
		for _, sub := range re.Sub {
			sum += regexReserve(sub)
		}
		return sum
	case syntax.OpAlternate:
		shortest := regexReserve(re.Sub[0])
		for _, sub := range re.Sub[1:] {
			shortest = min(shortest, regexReserve(sub))
		}
		return shortest
	}

	return 0
}

// Character classes in regexp/syntax are sorted pairs of inclusive bounds.
func regexClassContains(ranges []rune, c rune) bool {
	for i := 0; i < len(ranges); i += 2 {
		if c < ranges[i] {
			return false
		}
		if c <= ranges[i+1] {
			return true
		}
	}
	return false
}

// The surrogate range [0xd800, 0xe000) cannot be encoded in UTF-8.
const surrogateStart, surrogateEnd = 0xd800, 0xe000

func regexRangeSize(lo, hi rune) int {
	surrogates := max(0, min(hi+1, surrogateEnd)-max(lo, surrogateStart))
	return int(hi - lo + 1 - surrogates)
}

// regexConcat writes each of subs to b one after the other. Each sub gets what is left of the limit
// after the room the subs behind it need, so a sub never takes the room of the ones that follow.
func regexConcat(f *Faker, b *strings.Builder, subs []*syntax.Regexp, limit int) {
	// A single sub needs no room kept behind it
	if len(subs) == 1 {
		b.WriteString(regexGenerate(f, subs[0], limit))
		return
	}

	reserved := 0
	for _, rs := range subs {
		reserved += regexReserve(rs)
	}

	start := b.Len()
	for _, rs := range subs {
		reserved -= regexReserve(rs)
		b.WriteString(regexGenerate(f, rs, limit-(b.Len()-start)-reserved))
	}
}

// regexRepeat generates the subs of re mandatory times and then up to optional more times.
// An optional repeat is only added while the rest of the limit can hold it, so the output stays a match
// even when repeats are nested, like (((a+)+)+)+.
func regexRepeat(f *Faker, re *syntax.Regexp, mandatory, optional, limit int) string {
	size := 0
	for _, rs := range re.Sub {
		size += regexReserve(rs)
	}

	var b strings.Builder
	for i := range mandatory + optional {
		left := limit - b.Len()
		if i < mandatory {
			// Keep room for the mandatory repeats after this one
			left -= (mandatory - 1 - i) * size
		} else if left < size {
			break
		}
		regexConcat(f, &b, re.Sub, left)
	}
	return b.String()
}

func regexGenerate(f *Faker, re *syntax.Regexp, limit int) string {
	// Every part gets at least the room for its shortest match (regexConcat and regexRepeat keep it free),
	// so this is a safety net that should not be reached
	if limit < 0 {
		panic("Length limit reached when generating output")
	}

	op := re.Op
	switch op {
	case syntax.OpNoMatch: // matches no strings
		// Do Nothing
	case syntax.OpEmptyMatch: // matches empty string
		return ""
	case syntax.OpLiteral: // matches Runes sequence
		var b strings.Builder
		for _, ru := range re.Rune {
			b.WriteRune(ru)
		}
		return b.String()
	case syntax.OpCharClass: // matches Runes interpreted as range pair list
		// Prefer the usual characters for negated classes, in the same order for seeded fakers.
		// A class such as [^[:ascii:]] has no such characters, so use its ranges below.
		if len(re.Rune) > 0 && re.Rune[len(re.Rune)-1] == unicode.MaxRune {
			chars := make([]byte, 0, len(allStr))
			for i := range len(allStr) {
				if regexClassContains(re.Rune, rune(allStr[i])) {
					chars = append(chars, allStr[i])
				}
			}
			if len(chars) > 0 {
				return string(chars[f.IntN(len(chars))])
			}
		}

		size := 0
		for i := 0; i < len(re.Rune); i += 2 {
			size += regexRangeSize(re.Rune[i], re.Rune[i+1])
		}
		r := f.IntN(size)
		for i := 0; i < len(re.Rune); i += 2 {
			lo, hi := re.Rune[i], re.Rune[i+1]
			n := regexRangeSize(lo, hi)
			if r < n {
				c := lo + rune(r)
				if lo < surrogateEnd && c >= surrogateStart {
					c += surrogateEnd - max(lo, surrogateStart)
				}
				return string(c)
			}
			r -= n
		}
		return ""
	case syntax.OpAnyCharNotNL, syntax.OpAnyChar: // matches any character(and except newline)
		return randCharacter(f, allStr)
	case syntax.OpBeginLine: // matches empty string at beginning of line
	case syntax.OpEndLine: // matches empty string at end of line
	case syntax.OpBeginText: // matches empty string at beginning of text
	case syntax.OpEndText: // matches empty string at end of text
	case syntax.OpWordBoundary: // matches word boundary `\b`
	case syntax.OpNoWordBoundary: // matches word non-boundary `\B`
	case syntax.OpCapture: // capturing subexpression with index Cap, optional name Name
		return regexGenerate(f, re.Sub0[0], limit)
	case syntax.OpStar: // matches Sub[0] zero or more times
		return regexRepeat(f, re, 0, number(f, 0, 10), limit)
	case syntax.OpPlus: // matches Sub[0] one or more times
		return regexRepeat(f, re, 1, number(f, 1, 10)-1, limit)
	case syntax.OpQuest: // matches Sub[0] zero or one times
		size := 0
		for _, rs := range re.Sub {
			size += regexReserve(rs)
		}

		// The bound is drawn on each pass on purpose, it is at most 1 so the count is right,
		// and drawing it once would change the seeded output
		var b strings.Builder
		for i := 0; i < number(f, 0, 1); i++ {
			if limit-b.Len() < size {
				break
			}
			regexConcat(f, &b, re.Sub, limit-b.Len())
		}
		return b.String()
	case syntax.OpRepeat: // matches Sub[0] at least Min times, at most Max (Max == -1 is no limit)
		most := re.Max
		if most == -1 {
			// The same as a{n}a*
			most = re.Min + 10
		}
		count := 0
		if most > re.Min {
			count = f.IntN(most - re.Min + 1)
		}
		return regexRepeat(f, re, re.Min, count, limit)
	case syntax.OpConcat: // matches concatenation of Subs
		var b strings.Builder
		regexConcat(f, &b, re.Sub, limit)
		return b.String()
	case syntax.OpAlternate: // matches alternation of Subs
		// Pick from the subs that fit in the limit, at least the shortest one does
		subs := re.Sub
		for _, rs := range re.Sub {
			if regexReserve(rs) > limit {
				subs = nil
				break
			}
		}
		if subs == nil {
			for _, rs := range re.Sub {
				if regexReserve(rs) <= limit {
					subs = append(subs, rs)
				}
			}
		}
		return regexGenerate(f, subs[number(f, 0, len(subs)-1)], limit)
	}

	return ""
}

// Map will generate a random set of map data
func Map() map[string]any { return mapFunc(GlobalFaker) }

// Map will generate a random set of map data
func (f *Faker) Map() map[string]any { return mapFunc(f) }

func mapFunc(f *Faker) map[string]any {
	m := map[string]any{}

	randWordType := func() string {
		s := randomString(f, []string{"lorem", "bs", "job", "name", "address"})
		switch s {
		case "bs":
			return bs(f)
		case "job":
			return jobTitle(f)
		case "name":
			return name(f)
		case "address":
			return street(f) + ", " + city(f) + ", " + state(f) + " " + zip(f)
		}
		return word(f)
	}

	randSlice := func() []string {
		var sl []string
		for range number(f, 3, 10) {
			sl = append(sl, word(f))
		}
		return sl
	}

	for range number(f, 3, 10) {
		t := randomString(f, []string{"string", "int", "float", "slice", "map"})
		switch t {
		case "string":
			m[word(f)] = randWordType()
		case "int":
			m[word(f)] = number(f, 1, 10000000)
		case "float":
			m[word(f)] = float32Range(f, 1, 1000000)
		case "slice":
			m[word(f)] = randSlice()
		case "map":
			mm := map[string]any{}
			tt := randomString(f, []string{"string", "int", "float", "slice"})
			switch tt {
			case "string":
				mm[word(f)] = randWordType()
			case "int":
				mm[word(f)] = number(f, 1, 10000000)
			case "float":
				mm[word(f)] = float32Range(f, 1, 1000000)
			case "slice":
				mm[word(f)] = randSlice()
			}
			m[word(f)] = mm
		}
	}

	return m
}

func addGenerateLookup() {
	AddFuncLookup("generate", Info{
		Display:     "Generate",
		Category:    "generate",
		Description: "Random string generated from string value based upon available data sets",
		Example:     "{firstname} {lastname} {email} - Markus Moen markusmoen@pagac.net",
		Output:      "string",
		Aliases: []string{
			"template expander",
			"placeholder interpolator",
			"variable substitution",
			"token formatter",
			"pattern builder",
			"macro resolver",
		},
		Keywords: []string{
			"upon", "datasets", "random",
			"string", "value", "available", "data",
			"sets", "based",
		},
		Params: []Param{
			{Field: "str", Display: "String", Type: "string", Description: "String value to generate from"},
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			str, err := info.GetString(m, "str")
			if err != nil {
				return nil, err
			}

			// Limit the length of the string passed
			if len(str) > 1000 {
				return nil, errors.New("string length is too large. limit to 1000 characters")
			}

			return generate(f, str)
		},
	})

	AddFuncLookup("fixed_width", Info{
		Display:     "Fixed Width",
		Category:    "generate",
		Description: "Fixed width rows of output data based on input fields",
		Example: `Name               Email                          Password         Age
Markus Moen        sylvanmraz@murphy.net          6VlvH6qqXc7g     13
Alayna Wuckert     santinostanton@carroll.biz     g7sLrS0gEwLO     46
Lura Lockman       zacherykuhic@feil.name         S8gV7Z64KlHG     12`,
		Output:      "[]byte",
		ContentType: "text/plain",
		Aliases: []string{
			"fixed rows", "columnar data", "padded text", "aligned output", "structured fields",
		},
		Keywords: []string{
			"tabular", "data", "format", "alignment", "columns", "rows", "layout", "monospace", "table", "presentation",
		},
		Params: []Param{
			{Field: "rowcount", Display: "Row Count", Type: "int", Default: "10", Description: "Number of rows"},
			{Field: "fields", Display: "Fields", Type: "[]Field", Description: "Fields name, function and params"},
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			co := FixedWidthOptions{}

			rowCount, err := info.GetInt(m, "rowcount")
			if err != nil {
				return nil, err
			}

			co.RowCount = rowCount

			fields, _ := info.GetStringArray(m, "fields")

			// Check to make sure fields has length
			if len(fields) > 0 {
				co.Fields = make([]Field, len(fields))
				for i, f := range fields {
					// Unmarshal fields string into fields array
					err = json.Unmarshal([]byte(f), &co.Fields[i])
					if err != nil {
						return nil, err
					}
				}
			} else {
				return nil, errors.New("missing fields")
			}

			out, err := fixeWidthFunc(f, &co)
			if err != nil {
				return nil, err
			}

			return out, nil
		},
	})

	AddFuncLookup("regex", Info{
		Display:     "Regex",
		Category:    "generate",
		Description: "Pattern-matching tool used in text processing to search and manipulate strings",
		Example:     "[abcdef]{5} - affec",
		Output:      "string",
		Aliases: []string{
			"regular expression",
			"string matcher",
			"text parser",
			"pattern engine",
			"token analyzer",
			"rule evaluator",
		},
		Keywords: []string{
			"strings", "re2", "syntax",
			"pattern-matching", "tool", "search",
			"validation", "compile", "replace",
		},
		Params: []Param{
			{Field: "str", Display: "String", Type: "string", Description: "Regex RE2 syntax string"},
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			str, err := info.GetString(m, "str")
			if err != nil {
				return nil, err
			}

			// Limit the length of the string passed
			if len(str) > 500 {
				return nil, errors.New("string length is too large. limit to 500 characters")
			}

			return regex(f, str), nil
		},
	})

	AddFuncLookup("map", Info{
		Display:     "Map",
		Category:    "generate",
		Description: "Data structure that stores key-value pairs",
		Example: `{
	"software": 7518355,
	"that": ["despite", "pack", "whereas", "recently", "there", "anyone", "time", "read"],
	"use": 683598,
	"whom": "innovate",
	"yourselves": 1987784
}`,
		Output:      "map[string]any",
		ContentType: "application/json",
		Aliases: []string{
			"associative array",
			"lookup table",
			"symbol table",
			"keyed collection",
			"map structure",
			"object store",
		},
		Keywords: []string{
			"stores", "key", "value",
			"dictionary", "hash", "collection",
			"pairs", "keys", "values", "structure",
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			return mapFunc(f), nil
		},
	})
}
