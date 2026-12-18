package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/brianvoe/gofakeit/v7"
)

var errNoFuncRunMsg = errors.New("could not find function to run\nrun gofakeit help or gofakeit list for available functions")

func main() {
	args, loop, named, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	out, err := mainFunc(0, args, loop, named)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	// End text with a newline so the prompt starts on its own line. Binary output, like an image,
	// is written exactly as it was generated.
	if utf8.ValidString(out) && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	fmt.Print(out)
}

// parseArgs splits the flags from the arguments of the function. The loop flag is read as -loop=5 or -loop 5.
// Any other flag is a named param of the function, -fields=id:uuid or -indent for a bool, and is returned in
// the named map, a flag without a value has an empty value. A dash before a number is a sign and not a flag,
// so a negative number stays an argument.
func parseArgs(args []string) ([]string, int, map[string]string, error) {
	loop := 1
	cleanArgs := []string{}
	named := map[string]string{}
	for i := 0; i < len(args); i++ {
		if !isFlag(args[i]) {
			cleanArgs = append(cleanArgs, args[i])
			continue
		}

		name, value, hasValue := strings.Cut(strings.TrimLeft(args[i], "-"), "=")
		if name != "loop" {
			named[strings.ToLower(name)] = value
			continue
		}

		// The value can be the next argument
		if !hasValue {
			if i+1 >= len(args) {
				return nil, 0, nil, errors.New("The loop flag needs a number, like -loop=5")
			}
			i++
			value = args[i]
		}

		// convert string to int
		var err error
		loop, err = strconv.Atoi(value)
		if err != nil {
			return nil, 0, nil, errors.New("Error converting loop flag to int")
		}
	}

	return cleanArgs, loop, named, nil
}

// isFlag reports if an argument is a flag, a dash or two followed by a letter
func isFlag(arg string) bool {
	if len(arg) < 2 || arg[0] != '-' {
		return false
	}

	c := arg[1]
	return c == '-' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func mainFunc(seed uint64, args []string, loop int, named map[string]string) (string, error) {
	faker := gofakeit.New(seed)

	argsLen := len(args)

	// Make sure they passed first argument for function call
	if argsLen < 1 {
		return "", errNoFuncRunMsg
	}

	// Get function name
	function := args[0]

	// If function is help, give some information
	if function == "help" {
		// string builder
		var sb strings.Builder
		sb.WriteString("NAME\n")
		sb.WriteString("    gofakeit - Go fake data generator\n")
		sb.WriteString("\n")
		sb.WriteString("SYNOPSIS\n")
		sb.WriteString("    gofakeit list\n")
		sb.WriteString("    gofakeit list [category]\n")
		sb.WriteString("    gofakeit [function] [args]\n")
		sb.WriteString("    gofakeit [function] -loop=5\n")
		sb.WriteString("    gofakeit [function] -[param]=[value]\n")
		sb.WriteString("\n")
		sb.WriteString("DESCRIPTION\n")
		sb.WriteString("    gofakeit is a set of functions that allow you to generate random data.\n")
		sb.WriteString("\n")
		sb.WriteString("    Params are passed in order after the function, or by name as -[param]=[value].\n")
		sb.WriteString("    Run gofakeit list [category] [function] to see the params of a function.\n")
		sb.WriteString("\n")
		sb.WriteString("    Fields, for json, csv, xml, sql and fixed_width, are a comma separated list of\n")
		sb.WriteString("    name:function, or a json array of fields when a function needs params.\n")
		sb.WriteString("        gofakeit json -fields=id:uuid,name:firstname,email -rowcount=3 -indent\n")
		sb.WriteString("        gofakeit csv -fields='[{\"name\":\"age\",\"function\":\"number\",\"params\":{\"min\":\"18\",\"max\":\"65\"}}]'\n")
		return sb.String(), nil
	}

	// If function is list output list
	if function == "list" {
		selectedCat := ""
		if argsLen >= 2 {
			selectedCat = args[1]
		}

		selectedFunc := ""
		if argsLen >= 3 {
			selectedFunc = args[2]
		}

		return listOutput(selectedCat, selectedFunc), nil
	}

	// Loop through loop and append to output and join on \n
	sa := []string{}
	for range loop {
		funcStr, err := runFunction(faker, function, args, named)
		if err != nil {
			return "", err
		}
		sa = append(sa, funcStr)
	}

	return strings.Join(sa, "\n"), nil
}

func runFunction(faker *gofakeit.Faker, function string, args []string, named map[string]string) (string, error) {
	// Lookup fake data method
	info := gofakeit.GetFuncLookup(function)
	if info == nil {
		return "", errNoFuncRunMsg
	}

	// Arguments after the function name fill the params in order
	params := gofakeit.NewMapParams()
	for i, arg := range args[1:] {
		if i >= len(info.Params) {
			break
		}
		if err := setParam(params, info.Params[i], arg); err != nil {
			return "", err
		}
	}

	// Named params replace the ones given in order. A flag that is not a param of the function is ignored.
	for _, p := range info.Params {
		value, ok := named[strings.ToLower(p.Field)]
		if !ok {
			continue
		}
		if value == "" {
			if p.Type != "bool" {
				return "", fmt.Errorf("-%s needs a value, like -%s=%s", p.Field, p.Field, paramExample(p))
			}
			value = "true"
		}
		delete(*params, p.Field)
		if err := setParam(params, p, value); err != nil {
			return "", err
		}
	}

	value, err := info.Generate(faker, params, info)
	if err != nil {
		// Say how to pass a param the function needs
		if field, missing := strings.CutPrefix(err.Error(), "could not find field: "); missing {
			for _, p := range info.Params {
				if p.Field == field {
					return "", fmt.Errorf("%s needs %s, like -%s=%s\nrun gofakeit list %s %s to see its params",
						function, p.Field, p.Field, paramExample(p), info.Category, function)
				}
			}
		}
		return "", err
	}

	return formatValue(value)
}

// setParam adds a param value from the command line. Lists are comma separated, and fields are read
// by parseFields.
func setParam(params *gofakeit.MapParams, p gofakeit.Param, value string) error {
	switch {
	case p.Type == "[]Field":
		fields, err := parseFields(value)
		if err != nil {
			return fmt.Errorf("%s: %w", p.Field, err)
		}
		for _, f := range fields {
			params.Add(p.Field, f)
		}
	case strings.HasPrefix(p.Type, "[]"):
		for _, v := range strings.Split(value, ",") {
			params.Add(p.Field, v)
		}
	default:
		params.Add(p.Field, value)
	}
	return nil
}

// parseFields reads fields from the command line and returns each field as json, the way the lookups read
// them. Fields are a json array of fields, a single json field, or a comma separated list of name:function,
// where a name on its own is also the function, like id:uuid,firstname,email.
func parseFields(value string) ([]string, error) {
	value = strings.TrimSpace(value)

	// Json array or a single json field
	if strings.HasPrefix(value, "[") || strings.HasPrefix(value, "{") {
		var raw []json.RawMessage
		if strings.HasPrefix(value, "{") {
			value = "[" + value + "]"
		}
		if err := json.Unmarshal([]byte(value), &raw); err != nil {
			return nil, fmt.Errorf("invalid json fields: %w", err)
		}

		fields := make([]string, len(raw))
		for i, r := range raw {
			var f gofakeit.Field
			if err := json.Unmarshal(r, &f); err != nil {
				return nil, fmt.Errorf("invalid json field %s: %w", r, err)
			}
			if f.Name == "" || f.Function == "" {
				return nil, fmt.Errorf("field %s needs a name and a function", r)
			}
			fields[i] = string(r)
		}
		return fields, nil
	}

	// Comma separated name:function
	fields := []string{}
	for _, item := range strings.Split(value, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}

		name, function, hasFunction := strings.Cut(item, ":")
		name, function = strings.TrimSpace(name), strings.TrimSpace(function)
		if !hasFunction {
			function = name
		}
		if name == "" || function == "" {
			return nil, fmt.Errorf("field %q needs a name and a function, like name:firstname", item)
		}
		f, err := json.Marshal(map[string]string{"name": name, "function": function})
		if err != nil {
			return nil, err
		}
		fields = append(fields, string(f))
	}
	if len(fields) == 0 {
		return nil, errors.New("no fields given, like id:uuid,name:firstname")
	}
	return fields, nil
}

// paramExample gives an example value for a param in error messages
func paramExample(p gofakeit.Param) string {
	switch {
	case p.Type == "[]Field":
		return "id:uuid,name:firstname"
	case p.Default != "":
		return p.Default
	case strings.HasPrefix(p.Type, "[]"):
		return "a,b,c"
	case p.Type == "int" || p.Type == "uint" || p.Type == "float":
		return "10"
	default:
		return "value"
	}
}

// formatValue turns a generated value into text the same way the server does. Bytes are a finished
// document (json, csv, xml, images) and are written as they are. Times are written as RFC3339, like the
// date function. Strings, numbers, bools and types with their own String method are printed as they are.
// Structs, maps and slices are encoded as json.
func formatValue(value any) (string, error) {
	if b, isBytes := value.([]byte); isBytes {
		return string(b), nil
	}
	if t, isTime := value.(time.Time); isTime {
		return t.Format(time.RFC3339), nil
	}
	if s, isStringer := value.(fmt.Stringer); isStringer {
		return s.String(), nil
	}

	switch reflect.ValueOf(value).Kind() {
	case reflect.Invalid, reflect.Bool, reflect.String,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return fmt.Sprintf("%v", value), nil
	}

	buf := &bytes.Buffer{}
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(value); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

func stringInSlice(a string, list []string) bool {
	return slices.Contains(list, a)
}

func listOutput(selectedCategory string, selectedFunction string) string {
	// Determine space or no space
	functionSpace := ""
	if selectedCategory == "" {
		functionSpace = "    "
	}

	// Get list of categories
	categories := []string{}
	for _, l := range gofakeit.FuncLookups {
		// If selected category is set only grab of that category
		if selectedCategory != "" && selectedCategory != l.Category {
			continue
		}

		if !stringInSlice(l.Category, categories) {
			categories = append(categories, l.Category)
		}
	}

	// Sort categories
	sort.Strings(categories)

	// Put together an array or strings
	outArray := []string{}

	for i := 0; i < len(categories); i++ {
		// Write category only if category and function are not set
		if selectedCategory == "" && selectedFunction == "" {
			outArray = append(outArray, categories[i])
		}

		// Get all functions for category
		funcNames := []string{}
		for fName, l := range gofakeit.FuncLookups {
			if categories[i] == l.Category && !stringInSlice(fName, funcNames) {
				funcNames = append(funcNames, fName)
			}
		}

		// Sort function names
		sort.Strings(funcNames)

		// Output func info
		for _, fName := range funcNames {
			// If selected function is set only grab that function
			if selectedFunction != "" && selectedFunction != fName {
				continue
			}

			// Get function info
			info := gofakeit.GetFuncLookup(fName)
			outArray = append(outArray, fmt.Sprintf("%s%s - %s", functionSpace, fName, info.Description))
			for _, p := range info.Params {
				// Build string for param using string builder
				var sb strings.Builder
				sb.WriteString(functionSpace)
				sb.WriteString("    ") // Add space for param
				sb.WriteString(fmt.Sprintf("Name: %s", p.Field))
				sb.WriteString(fmt.Sprintf(" Type: %s", p.Type))
				sb.WriteString(fmt.Sprintf(" Default: %s", p.Default))
				sb.WriteString(fmt.Sprintf(" Description: %s", p.Description))
				outArray = append(outArray, sb.String())
			}
		}
	}

	// Loop through array and write to string builder
	var sb strings.Builder
	for i, s := range outArray {
		sb.WriteString(s)

		// Only add new line if not last item
		if i != len(outArray)-1 {
			sb.WriteString("\n")
		}
	}

	// Return the built string
	return sb.String()
}
