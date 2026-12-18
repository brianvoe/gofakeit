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

	"github.com/brianvoe/gofakeit/v7"
)

var errNoFuncRunMsg = errors.New("could not find function to run\nrun gofakeit help or gofakeit list for available functions")

func main() {
	args, loop, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	out, err := mainFunc(0, args, loop)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	fmt.Printf("%s", out)
}

// parseArgs splits the flags from the arguments of the function. The loop flag is read as -loop=5 or -loop 5,
// any other flag is ignored. A dash before a number is a sign and not a flag, so a negative number stays an argument.
func parseArgs(args []string) ([]string, int, error) {
	loop := 1
	cleanArgs := []string{}
	for i := 0; i < len(args); i++ {
		if !isFlag(args[i]) {
			cleanArgs = append(cleanArgs, args[i])
			continue
		}

		name, value, hasValue := strings.Cut(strings.TrimLeft(args[i], "-"), "=")
		if name != "loop" {
			continue
		}

		// The value can be the next argument
		if !hasValue {
			if i+1 >= len(args) {
				return nil, 0, errors.New("The loop flag needs a number, like -loop=5")
			}
			i++
			value = args[i]
		}

		// convert string to int
		var err error
		loop, err = strconv.Atoi(value)
		if err != nil {
			return nil, 0, errors.New("Error converting loop flag to int")
		}
	}

	return cleanArgs, loop, nil
}

// isFlag reports if an argument is a flag, a dash or two followed by a letter
func isFlag(arg string) bool {
	if len(arg) < 2 || arg[0] != '-' {
		return false
	}

	c := arg[1]
	return c == '-' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func mainFunc(seed uint64, args []string, loop int) (string, error) {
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
		sb.WriteString("\n")
		sb.WriteString("DESCRIPTION\n")
		sb.WriteString("    gofakeit is a set of functions that allow you to generate random data.\n")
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
		funcStr, err := runFunction(faker, function, args)
		if err != nil {
			return "", err
		}
		sa = append(sa, funcStr)
	}

	return strings.Join(sa, "\n"), nil
}

func runFunction(faker *gofakeit.Faker, function string, args []string) (string, error) {
	argsLen := len(args)

	// Lookup fake data method
	info := gofakeit.GetFuncLookup(function)
	if info == nil {
		return "", errNoFuncRunMsg
	}

	// Set function and params
	params := gofakeit.NewMapParams()
	paramsLen := len(info.Params)
	if paramsLen > 0 {
		for i := range argsLen {
			if i == 0 {
				continue
			}

			// Map argument to param field
			if paramsLen >= i {
				p := info.Params[i-1]
				if strings.Contains(p.Type, "[]") {
					args := strings.Split(args[i], ",")
					for _, arg := range args {
						params.Add(p.Field, arg)
					}
				} else {
					params.Add(p.Field, args[i])
				}
			}
		}
	}

	value, err := info.Generate(faker, params, info)
	if err != nil {
		return "", err
	}

	return formatValue(value)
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
