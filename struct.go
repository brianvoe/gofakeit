package gofakeit

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// RecursiveDepth controls the maximum recursion depth when populating structs.
// Increase if your data structures are deeply nested; decrease to be more conservative.
var RecursiveDepth = 10

// Struct fills in exported fields of a struct with random data
// based on the value of `fake` tag of exported fields
// or with the result of a call to the Fake() method
// if the field type implements `Fakeable`.
// Use `fake:"skip"` to explicitly skip an element.
// All built-in types are supported, with templating support
// for string types.
func Struct(v any) error { return structFunc(GlobalFaker, v) }

// Struct fills in exported fields of a struct with random data
// based on the value of `fake` tag of exported fields.
// Use `fake:"skip"` to explicitly skip an element.
// All built-in types are supported, with templating support
// for string types.
func (f *Faker) Struct(v any) error { return structFunc(f, v) }

func structFunc(f *Faker, v any) error {
	rv := reflect.ValueOf(v)
	if !rv.IsValid() || (rv.Kind() == reflect.Pointer && rv.IsNil()) {
		return errors.New("cannot populate a nil Struct destination")
	}
	return r(f, rv.Type(), rv, "", "", 0, 0)
}

// isJSONRawMessage reports whether t is encoding/json.RawMessage.
func isJSONRawMessage(t reflect.Type) bool {
	if t.PkgPath() == "encoding/json" && t.Name() == "RawMessage" {
		return true
	}
	return t.PkgPath() == "encoding/json/jsontext" && t.Name() == "Value" && t.Kind() == reflect.Slice && t.Elem().Kind() == reflect.Uint8
}

// r fills in v based on the fake tag of the field. The format tag of the field is only used by times.
func r(f *Faker, t reflect.Type, v reflect.Value, tag string, format string, size int, depth int) error {
	// Handle special types

	// encoding/json has two special types: RawMessage and Number.
	// As of Go 1.27, RawMessage is an alias of encoding/json/jsontext.Value,
	// so reflect reports that name instead of RawMessage.
	if isJSONRawMessage(t) {
		return rJsonRawMessage(f, v, tag)
	}
	if t.PkgPath() == "encoding/json" && t.Name() == "Number" {
		return rJsonNumber(f, v, tag)
	}

	// Handle generic types
	switch t.Kind() {
	case reflect.Pointer:
		return rPointer(f, t, v, tag, format, size, depth)
	case reflect.Struct:
		return rStruct(f, t, v, tag, format, depth)
	case reflect.String:
		return rString(f, t, v, tag)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return rUint(f, t, v, tag)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rInt(f, t, v, tag)
	case reflect.Float32, reflect.Float64:
		return rFloat(f, t, v, tag)
	case reflect.Bool:
		return rBool(f, t, v, tag)
	case reflect.Array, reflect.Slice:
		return rSlice(f, t, v, tag, format, size, depth)
	case reflect.Map:
		return rMap(f, t, v, tag, size, depth)
	}

	return nil
}

func rCustom(f *Faker, v reflect.Value, tag string) error {
	// If tag is empty return error
	if tag == "" {
		return errors.New("tag is empty")
	}

	fName, fParams := parseNameAndParamsFromTag(tag)
	info := GetFuncLookup(fName)

	// Check to see if it's a replaceable lookup function
	if info == nil {
		return fmt.Errorf("function %q not found", tag)
	}

	// Parse map params
	mapParams, err := parseMapParams(info, fParams)
	if err != nil {
		return err
	}

	// Call function
	fValue, err := info.Generate(f, mapParams, info)
	if err != nil {
		return err
	}

	fieldElem := reflect.ValueOf(fValue)
	if !fieldElem.IsValid() {
		return fmt.Errorf("lookup %q returned nil", fName)
	}
	if fieldElem.Kind() == reflect.Pointer {
		fieldElem = fieldElem.Elem()
	}

	// Check if field kind is the same as the expected type
	if fieldElem.Kind() != v.Kind() {
		// return error saying the field and kinds that do not match
		return errors.New("field kind " + fieldElem.Kind().String() + " does not match expected kind " + v.Kind().String())
	}

	if !fieldElem.CanConvert(v.Type()) {
		return fmt.Errorf("cannot convert lookup result %s to %s", fieldElem.Type(), v.Type())
	}

	// Set the value
	v.Set(fieldElem.Convert(v.Type()))

	// If a function is called to set the struct
	// stop from going through sub fields
	return nil
}

func rStruct(f *Faker, t reflect.Type, v reflect.Value, tag string, format string, depth int) error {
	// Prevent recursing deeper than configured levels
	if depth >= RecursiveDepth {
		return nil
	}

	// Check if tag exists, if so run custom function
	if t.Name() != "" && tag != "" {
		err := rCustom(f, v, tag)
		if err != nil && t == reflect.TypeFor[time.Time]() {
			// A time in a slice or array can also come from text, like a time field
			return rTime(f, v, tag, format)
		}
		return err
	}

	// Check if struct is fakeable
	if isFakeable(t) {
		value, err := callFake(f, v, reflect.Struct)
		if err != nil {
			return err
		}

		v.Set(reflect.ValueOf(value))
		return nil
	}

	// A time in a slice, array or map has no exported fields to fill in
	if t == reflect.TypeFor[time.Time]() && v.CanSet() {
		v.Set(reflect.ValueOf(date(f)))
		return nil
	}

	// Loop through all the fields of the struct
	n := t.NumField()
	for i := range n {
		elementT := t.Field(i)
		elementV := v.Field(i)
		fakeTag, ok := elementT.Tag.Lookup("fake")

		// Check whether or not to skip this field
		if ok && fakeTag == "skip" || fakeTag == "-" {
			// Do nothing, skip it
			continue
		}

		// Check to make sure you can set it or that it's an embedded(anonymous) struct,
		// which can have exported fields even if the struct itself is unexported
		if !elementV.CanSet() && !(elementT.Anonymous && isStructOrPointer(elementT.Type)) {
			continue
		}

		// Check if reflect type is of values we can specifically set
		elemStr := elementT.Type.String()
		switch elemStr {
		case "time.Time", "*time.Time":
			// Check if element is a pointer
			elemV := elementV
			if elemStr == "*time.Time" {
				elemV = reflect.New(elementT.Type.Elem()).Elem()
			}

			// Run rTime on the element
			err := rTime(f, elemV, fakeTag, elementT.Tag.Get("format"))
			if err != nil {
				return err
			}

			if elemStr == "*time.Time" {
				elementV.Set(elemV.Addr())
			}

			continue
		}

		// Check if fakesize is set
		size := -1 // Set to -1 to indicate fakesize was not set
		fs, ok := elementT.Tag.Lookup("fakesize")
		if ok {
			var err error

			// Check if size has params separated by ,
			if strings.Contains(fs, ",") {
				sizeSplit := strings.SplitN(fs, ",", 2)
				if len(sizeSplit) == 2 {
					var sizeMin int
					var sizeMax int

					sizeMin, err = strconv.Atoi(sizeSplit[0])
					if err != nil {
						return err
					}
					sizeMax, err = strconv.Atoi(sizeSplit[1])
					if err != nil {
						return err
					}

					size = f.IntN(sizeMax-sizeMin+1) + sizeMin
				}
			} else {
				size, err = strconv.Atoi(fs)
				if err != nil {
					return err
				}
			}
		}

		// Recursively call r() to fill in the struct
		err := r(f, elementT.Type, elementV, fakeTag, elementT.Tag.Get("format"), size, depth+1)
		if err != nil {
			return err
		}
	}

	return nil
}

// isStructOrPointer reports whether t is a struct or a pointer to a struct
func isStructOrPointer(t reflect.Type) bool {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t.Kind() == reflect.Struct
}

func rPointer(f *Faker, t reflect.Type, v reflect.Value, tag string, format string, size int, depth int) error {
	elemT := t.Elem()
	// Prevent recursing deeper than configured levels
	if depth >= RecursiveDepth {
		return nil
	}

	if v.IsNil() {
		if !v.CanSet() {
			return nil
		}
		nv := reflect.New(elemT).Elem()
		err := r(f, elemT, nv, tag, format, size, depth+1)
		if err != nil {
			return err
		}

		v.Set(nv.Addr())
	} else {
		err := r(f, elemT, v.Elem(), tag, format, size, depth+1)
		if err != nil {
			return err
		}
	}

	return nil
}

func rSlice(f *Faker, t reflect.Type, v reflect.Value, tag string, format string, size int, depth int) error {
	// If you cant even set it dont even try
	if !v.CanSet() {
		return errors.New("cannot set slice")
	}

	// Prevent recursing deeper than configured levels
	if depth >= RecursiveDepth {
		return nil
	}

	// Check if tag exists, if so run custom function
	if t.Name() != "" && tag != "" {
		// Check to see if custom function works if not continue to normal loop of values
		err := rCustom(f, v, tag)
		if err == nil {
			return nil
		}
	} else if isFakeable(t) {
		value, err := callFake(f, v, reflect.Slice, reflect.Array)
		if err != nil {
			return err
		}

		v.Set(reflect.ValueOf(value))
		return nil
	}

	// Grab original size to use if needed for sub arrays
	ogSize := size

	// If the value has a len and is less than the size
	// use that instead of the requested size
	elemLen := v.Len()
	if t.Kind() == reflect.Array && elemLen == 0 {
		return nil
	}
	if elemLen == 0 && size == -1 {
		size = number(f, 1, 10)
	} else if elemLen != 0 && (size == -1 || elemLen < size) {
		size = elemLen
	}

	// Get the element type
	elemT := t.Elem()

	// Fill existing elements in place so skipped fields and pointers survive.
	// Only a slice that started empty needs new elements.
	for i := 0; i < size; i++ {
		var elem reflect.Value
		if elemLen != 0 {
			elem = v.Index(i)
		} else {
			elem = reflect.New(elemT).Elem()
		}
		if err := r(f, elemT, elem, tag, format, ogSize, depth+1); err != nil {
			return err
		}
		if elemLen == 0 {
			v.Set(reflect.Append(v, elem))
		}
	}

	return nil
}

func rMap(f *Faker, t reflect.Type, v reflect.Value, tag string, size int, depth int) error {
	// If you cant even set it dont even try
	if !v.CanSet() {
		return errors.New("cannot set slice")
	}

	// Prevent recursing deeper than configured levels
	if depth >= RecursiveDepth {
		return nil
	}

	// Check if tag exists, if so run custom function
	if tag != "" {
		return rCustom(f, v, tag)
	} else if isFakeable(t) && size <= 0 {
		// Only call custom function if no fakesize is specified (size <= 0)
		value, err := callFake(f, v, reflect.Map)
		if err != nil {
			return err
		}

		v.Set(reflect.ValueOf(value))
		return nil
	}

	// Set a size
	newSize := size
	if newSize == -1 {
		newSize = number(f, 1, 10)
	}

	// Create new map based upon map key value type
	mapType := reflect.MapOf(t.Key(), t.Elem())
	newMap := reflect.MakeMap(mapType)

	for i := 0; i < newSize; i++ {
		// Create new key
		mapIndex := reflect.New(t.Key())
		err := r(f, t.Key(), mapIndex.Elem(), "", "", -1, depth+1)
		if err != nil {
			return err
		}

		// Create new value
		mapValue := reflect.New(t.Elem())
		err = r(f, t.Elem(), mapValue.Elem(), "", "", -1, depth+1)
		if err != nil {
			return err
		}

		newMap.SetMapIndex(mapIndex.Elem(), mapValue.Elem())
	}

	// Set newMap into struct field
	if t.Kind() == reflect.Pointer {
		v.Set(newMap.Elem())
	} else {
		v.Set(newMap)
	}

	return nil
}

func rString(f *Faker, t reflect.Type, v reflect.Value, tag string) error {
	if tag != "" {
		genStr, err := generate(f, tag)
		if err != nil {
			return err
		}

		v.SetString(genStr)
	} else if isFakeable(t) {
		value, err := callFake(f, v, reflect.String)
		if err != nil {
			return err
		}

		valueStr, ok := value.(string)
		if !ok {
			return errors.New("call to Fake method did not return a string")
		}
		v.SetString(valueStr)
	} else {
		genStr, err := generate(f, strings.Repeat("?", number(f, 4, 10)))
		if err != nil {
			return err
		}

		v.SetString(genStr)
	}

	return nil
}

func rInt(f *Faker, t reflect.Type, v reflect.Value, tag string) error {
	if tag != "" {
		genStr, err := generate(f, tag)
		if err != nil {
			return err
		}

		i, err := strconv.ParseInt(genStr, 10, t.Bits())
		if err != nil {
			return err
		}

		v.SetInt(i)
	} else if isFakeable(t) {
		value, err := callFake(f, v, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64)
		if err != nil {
			return err
		}

		// The method can return a wider type than the field
		n := reflect.ValueOf(value).Int()
		if v.OverflowInt(n) {
			return fmt.Errorf("call to Fake method returned %v for %s: %w", n, t, strconv.ErrRange)
		}
		v.SetInt(n)
	} else {
		// If no tag or error converting to int, set with random value
		switch t.Kind() {
		case reflect.Int:
			v.SetInt(int64Func(f))
		case reflect.Int8:
			v.SetInt(int64(int8Func(f)))
		case reflect.Int16:
			v.SetInt(int64(int16Func(f)))
		case reflect.Int32:
			v.SetInt(int64(int32Func(f)))
		case reflect.Int64:
			v.SetInt(int64Func(f))
		}
	}

	return nil
}

func rUint(f *Faker, t reflect.Type, v reflect.Value, tag string) error {
	if tag != "" {
		genStr, err := generate(f, tag)
		if err != nil {
			return err
		}

		u, err := strconv.ParseUint(genStr, 10, t.Bits())
		if err != nil {
			return err
		}

		v.SetUint(u)
	} else if isFakeable(t) {
		value, err := callFake(f, v, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64)
		if err != nil {
			return err
		}

		// The method can return a wider type than the field
		n := reflect.ValueOf(value).Uint()
		if v.OverflowUint(n) {
			return fmt.Errorf("call to Fake method returned %v for %s: %w", n, t, strconv.ErrRange)
		}
		v.SetUint(n)
	} else {
		// If no tag or error converting to uint, set with random value
		switch t.Kind() {
		case reflect.Uint:
			v.SetUint(f.Uint64())
		case reflect.Uint8:
			v.SetUint(uint64(uint8Func(f)))
		case reflect.Uint16:
			v.SetUint(uint64(uint16Func(f)))
		case reflect.Uint32:
			v.SetUint(uint64(uint32Func(f)))
		case reflect.Uint64:
			v.SetUint(f.Uint64())
		}
	}

	return nil
}

func rFloat(f *Faker, t reflect.Type, v reflect.Value, tag string) error {
	if tag != "" {
		genStr, err := generate(f, tag)
		if err != nil {
			return err
		}

		f, err := strconv.ParseFloat(genStr, t.Bits())
		if err != nil {
			return err
		}

		v.SetFloat(f)
	} else if isFakeable(t) {
		value, err := callFake(f, v, reflect.Float32, reflect.Float64)
		if err != nil {
			return err
		}

		// The method can return a wider type than the field
		n := reflect.ValueOf(value).Float()
		if v.OverflowFloat(n) {
			return fmt.Errorf("call to Fake method returned %v for %s: %w", n, t, strconv.ErrRange)
		}
		v.SetFloat(n)
	} else {
		// If no tag or error converting to float, set with random value
		switch t.Kind() {
		case reflect.Float64:
			v.SetFloat(float64Func(f))
		case reflect.Float32:
			v.SetFloat(float64(float32Func(f)))
		}
	}

	return nil
}

func rBool(f *Faker, t reflect.Type, v reflect.Value, tag string) error {
	if tag != "" {
		genStr, err := generate(f, tag)
		if err != nil {
			return err
		}

		b, err := strconv.ParseBool(genStr)
		if err != nil {
			return err
		}

		v.SetBool(b)
	} else if isFakeable(t) {
		value, err := callFake(f, v, reflect.Bool)
		if err != nil {
			return err
		}

		switch i := value.(type) {
		case bool:
			v.SetBool(bool(i))
		default:
			return errors.New("call to Fake method did not return a boolean")
		}
	} else {
		// If no tag or error converting to boolean, set with random value
		v.SetBool(boolFunc(f))
	}

	return nil
}

// rTime will set a time.Time field the best it can from either the default date tag or from the generate tag
func rTime(f *Faker, v reflect.Value, tag string, format string) error {
	if tag != "" {
		// Generate time
		timeOutput, err := generate(f, tag)
		if err != nil {
			return err
		}

		// Check to see if timeOutput has monotonic clock reading
		// if so, remove it. This is because time.Parse() does not
		// support parsing the monotonic clock reading
		if strings.Contains(timeOutput, " m=") {
			timeOutput = strings.Split(timeOutput, " m=")[0]
		}

		// Check to see if they are passing in a format	to parse the time
		timeFormat := ""
		if format != "" {
			timeFormat = javaDateTimeFormatToGolangFormat(format)
		} else {
			// If tag == "{date}" use time.RFC3339
			// They are attempting to use the default date lookup
			if tag == "{date}" {
				timeFormat = time.RFC3339
			} else if layout, ok := tagTimeLayout(tag); ok {
				// The tag says which format it writes the time in
				timeFormat = layout
			} else {
				// Default format of time.Now().String()
				timeFormat = "2006-01-02 15:04:05.999999999 -0700 MST"

				// A zone without a name has its offset again as the name, like +0545 +0545 in Nepal.
				// Parse only takes whole hours, like -03, as a name, so leave the second one out
				const offset = len(" +0545")
				if n := len(timeOutput) - offset; n >= offset && timeOutput[n:] == timeOutput[n-offset:n] {
					timeOutput = timeOutput[:n]
					timeFormat = strings.TrimSuffix(timeFormat, " MST")
				}
			}
		}

		timeStruct, err := parseStructTime(timeFormat, timeOutput)
		if err != nil {
			return err
		}

		v.Set(reflect.ValueOf(timeStruct))
		return nil
	}

	v.Set(reflect.ValueOf(date(f)))
	return nil
}

// tagTimeLayout returns the Go layout that a {date:...} or {daterange:...} tag writes its time in.
// It is the format param of the tag, or the default of that param if the tag does not have one.
func tagTimeLayout(tag string) (string, bool) {
	// The function has to be the whole tag, any text around it is not part of the layout
	if !strings.HasPrefix(tag, "{") || closingBrace(tag, 0) != len(tag)-1 {
		return "", false
	}

	name, params := parseNameAndParamsFromTag(tag)
	if name != "date" && name != "daterange" {
		return "", false
	}

	info := GetFuncLookup(name)
	if info == nil {
		return "", false
	}
	mapParams, err := parseMapParams(info, params)
	if err != nil {
		return "", false
	}
	format, err := info.GetString(mapParams, "format")
	if err != nil {
		return "", false
	}

	return dateLayout(format), true
}

// parseStructTime parses value with format. It retries with one-or-two-digit
// numeric fields, then with the value cut to the format length. The length cut
// is last so a long month name is not trimmed before a real parse.
func parseStructTime(format, value string) (time.Time, error) {
	if parsed, err := time.Parse(format, value); err == nil {
		return parsed, nil
	} else if parsed, ok := parseUnpaddedTime(format, value); ok {
		return parsed, nil
	}

	if len(value) > len(format) {
		prefix := value[:len(format)]
		if parsed, err := time.Parse(format, prefix); err == nil {
			return parsed, nil
		}
		if parsed, ok := parseUnpaddedTime(format, prefix); ok {
			return parsed, nil
		}
	}

	parsed, err := time.Parse(format, value)
	return parsed, err
}

func parseUnpaddedTime(format, value string) (time.Time, bool) {
	flexible, ok := unpaddedTimeFormat(format)
	if !ok {
		return time.Time{}, false
	}
	parsed, err := time.Parse(flexible, value)
	if err != nil {
		return time.Time{}, false
	}
	return parsed, true
}
