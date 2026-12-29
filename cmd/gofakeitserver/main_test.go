package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
)

func TestList(t *testing.T) {
	var response map[string]gofakeit.Info
	var statusCode int
	testRequest(&testRequestStruct{
		Testing:    t,
		Method:     "GET",
		Path:       "/list",
		Response:   &response,
		StatusCode: &statusCode,
	})

	if statusCode != 200 {
		t.Fatalf("Was expecting 200 got %d", statusCode)
	}

	if len(response) == 0 {
		t.Fatalf("Was expecting list length to be more than 0 got %d", len(response))
	}
}

func TestGetAllRequests(t *testing.T) {
	for field, info := range gofakeit.FuncLookups {
		mapData := url.Values{}
		if info.Params != nil && len(info.Params) != 0 {
			// Loop through params and add fields to mapdata
			for _, p := range info.Params {
				// If default is empty and has options randomly pick one
				if p.Default == "" && len(p.Options) != 0 {
					mapData.Add(p.Field, p.Options[faker.IntN(len(p.Options))])
					continue
				} else if p.Default != "" {
					// If p.Type is []uint, then we need to convert it to []string
					if strings.HasPrefix(p.Type, "[") {
						// Remove [] from type
						defaultClean := p.Default[1 : len(p.Default)-1]

						// Split on comma
						defaultSplit := strings.Split(defaultClean, ",")

						// Loop through defaultSplit and add to mapData
						for _, s := range defaultSplit {
							mapData.Add(p.Field, s)
						}
					} else {
						mapData.Add(p.Field, p.Default)
					}

					continue
				}

				switch p.Type {
				case "bool":
					mapData.Add(p.Field, fmt.Sprintf("%v", gofakeit.Bool()))
				case "string":
					mapData.Add(p.Field, gofakeit.Letter())
				case "uint":
					mapData.Add(p.Field, fmt.Sprintf("%v", gofakeit.Uint16()))
				case "int":
					mapData.Add(p.Field, fmt.Sprintf("%v", gofakeit.Int16()))
				case "float":
					mapData.Add(p.Field, fmt.Sprintf("%v", gofakeit.Float32()))
				case "[]string":
					mapData.Add(p.Field, gofakeit.Letter())
					mapData.Add(p.Field, gofakeit.Letter())
					mapData.Add(p.Field, gofakeit.Letter())
					mapData.Add(p.Field, gofakeit.Letter())
				case "[]int":
					mapData.Add(p.Field, fmt.Sprintf("%d", gofakeit.Int8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", gofakeit.Int8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", gofakeit.Int8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", gofakeit.Int8()))
				case "[]uint":
					mapData.Add(p.Field, fmt.Sprintf("%d", gofakeit.Uint8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", gofakeit.Uint8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", gofakeit.Uint8()))
					mapData.Add(p.Field, fmt.Sprintf("%d", gofakeit.Uint8()))
				case "[]float":
					mapData.Add(p.Field, fmt.Sprintf("%v", gofakeit.Float32()))
					mapData.Add(p.Field, fmt.Sprintf("%v", gofakeit.Float32()))
					mapData.Add(p.Field, fmt.Sprintf("%v", gofakeit.Float32()))
					mapData.Add(p.Field, fmt.Sprintf("%v", gofakeit.Float32()))
				case "[]Field":
					mapData.Add(p.Field, `{"name":"first_name","function":"firstname"}`)
				default:
					t.Fatalf("Looking for %s but switch case doesnt have it", p.Type)
				}
			}
		}

		var statusCode int
		testRequest(&testRequestStruct{
			Testing:     t,
			Method:      "GET",
			Path:        "/" + field,
			QueryParams: mapData,
			StatusCode:  &statusCode,
		})

		if statusCode != 200 {
			t.Fatalf("Was expecting 200 got %d, function %v, params %+v", statusCode, field, mapData)
		}
	}
}

func TestGetLookupNoParams(t *testing.T) {
	var response string
	var statusCode int
	testRequest(&testRequestStruct{
		Testing:    t,
		Method:     "GET",
		Path:       "/firstname",
		Response:   &response,
		StatusCode: &statusCode,
	})

	if statusCode != 200 {
		t.Fatalf("Was expecting 200 got %d", statusCode)
	}

	if response == "" {
		t.Fatalf("Was expecting a string with value got empty")
	}
}

func TestGetLookupWithParams(t *testing.T) {
	var response string
	var statusCode int
	testRequest(&testRequestStruct{
		Testing: t,
		Method:  "GET",
		Path:    "/password",
		QueryParams: url.Values{
			"length": []string{"5"},
		},
		Response:   &response,
		StatusCode: &statusCode,
	})

	if statusCode != 200 {
		t.Fatalf("Was expecting 200 got %d", statusCode)
	}

	if response == "" {
		t.Fatalf("Was expecting a string with value got empty")
	}

	if len(response) != 5 {
		t.Fatalf("Was expecting a string length of 5 got %d", len(response))
	}
}

func TestGetLookupWithoutOptionalParams(t *testing.T) {
	// The type and colors of svg and the data of template are optional
	status, _, body := getRaw(t, "/svg", url.Values{"width": {"20"}, "height": {"20"}})
	if status != 200 || !strings.HasPrefix(string(body), "<svg") {
		t.Fatalf("svg: expected 200 and an svg, got %d and %.60q", status, body)
	}

	status, _, body = getRaw(t, "/template", url.Values{"template": {"hello"}})
	if status != 200 || string(body) != "hello" {
		t.Fatalf("template: expected 200 and hello, got %d and %.60q", status, body)
	}
}

// getRaw makes a GET request and returns the status code, the content type and the body as they came
func getRaw(t *testing.T, path string, query url.Values) (int, string, []byte) {
	t.Helper()

	resp, err := http.Get(ts.URL + path + "?" + query.Encode())
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	return resp.StatusCode, resp.Header.Get("Content-Type"), body
}

func TestGetFunctionsReturningBytes(t *testing.T) {
	// The functions that return a finished document (json, csv, xml, images) are sent as they are
	// with their own content type, not as a base64 string inside json
	field := `{"name":"id","function":"autoincrement"}`

	status, contentType, body := getRaw(t, "/json", url.Values{"type": {"array"}, "rowcount": {"2"}, "fields": {field}})
	if status != 200 || contentType != "application/json" {
		t.Fatalf("json: expected 200 and application/json, got %d and %q", status, contentType)
	}
	var rows []map[string]any
	if err := json.Unmarshal(body, &rows); err != nil || len(rows) != 2 {
		t.Fatalf("json: expected 2 rows, got %q (%v)", body, err)
	}

	status, contentType, body = getRaw(t, "/csv", url.Values{"rowcount": {"2"}, "fields": {field}})
	if status != 200 || contentType != "text/csv" || string(body) != "id\n1\n2\n" {
		t.Fatalf("csv: expected 200, text/csv and the 3 lines, got %d, %q and %q", status, contentType, body)
	}

	status, contentType, body = getRaw(t, "/xml", url.Values{"type": {"single"}, "rowcount": {"1"}, "fields": {`{"name":"first","function":"firstname"}`}})
	if status != 200 || contentType != "application/xml" || !strings.HasPrefix(string(body), "<") {
		t.Fatalf("xml: expected 200, application/xml and a document, got %d, %q and %q", status, contentType, body)
	}

	status, contentType, body = getRaw(t, "/imagepng", url.Values{"width": {"16"}, "height": {"16"}})
	if status != 200 || contentType != "image/png" || !bytes.HasPrefix(body, []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatalf("imagepng: expected 200, image/png and a png, got %d, %q and %.12q", status, contentType, body)
	}

	status, contentType, body = getRaw(t, "/imagejpeg", url.Values{"width": {"16"}, "height": {"16"}})
	if status != 200 || contentType != "image/jpeg" || !bytes.HasPrefix(body, []byte("\xff\xd8")) {
		t.Fatalf("imagejpeg: expected 200, image/jpeg and a jpeg, got %d, %q and %.12q", status, contentType, body)
	}
}

func TestGetIntegerContentType(t *testing.T) {
	for _, path := range []string{"/int", "/int8", "/int16", "/int32", "/int64", "/uint", "/uint8", "/uint16", "/uint32", "/uint64"} {
		_, contentType, body := getRaw(t, path, url.Values{})
		if contentType != "text/plain; charset=utf-8" {
			t.Errorf("%s: was expecting text/plain, got %q with body %q", path, contentType, body)
		}
	}
}

func TestPostAllRequests(t *testing.T) {
	for field, info := range gofakeit.FuncLookups {
		var mapData map[string][]string
		if info.Params != nil && len(info.Params) != 0 {
			// Make sure mapdata is set
			if mapData == nil {
				mapData = make(map[string][]string)
			}

			// Loop through params and add fields to mapdata
			for _, p := range info.Params {
				// If default is empty and has options randomly pick one
				if p.Default == "" && len(p.Options) != 0 {
					mapData[p.Field] = []string{p.Options[rand.IntN(len(p.Options))]}
					continue
				} else if p.Default != "" {
					// If p.Type is []uint, then we need to convert it to []string
					if strings.HasPrefix(p.Type, "[") {
						// Remove [] from type
						defaultClean := p.Default[1 : len(p.Default)-1]
						mapData[p.Field] = strings.Split(defaultClean, ",")
					} else {
						mapData[p.Field] = []string{p.Default}
					}

					continue
				}

				switch p.Type {
				case "bool":
					mapData[p.Field] = []string{fmt.Sprintf("%v", gofakeit.Bool())}
				case "string":
					mapData[p.Field] = []string{gofakeit.Letter()}
				case "uint":
					mapData[p.Field] = []string{fmt.Sprintf("%v", gofakeit.Uint16())}
				case "int":
					mapData[p.Field] = []string{fmt.Sprintf("%v", gofakeit.Int16())}
				case "float":
					mapData[p.Field] = []string{fmt.Sprintf("%v", gofakeit.Float32())}
				case "[]string":
					mapData[p.Field] = []string{gofakeit.Letter(), gofakeit.Letter(), gofakeit.Letter(), gofakeit.Letter()}
				case "[]int":
					mapData[p.Field] = []string{fmt.Sprintf("%d", gofakeit.Int8()), fmt.Sprintf("%d", gofakeit.Int8()), fmt.Sprintf("%d", gofakeit.Int8()), fmt.Sprintf("%d", gofakeit.Int8())}
				case "[]uint":
					mapData[p.Field] = []string{fmt.Sprintf("%d", gofakeit.Uint8()), fmt.Sprintf("%d", gofakeit.Uint8()), fmt.Sprintf("%d", gofakeit.Uint8()), fmt.Sprintf("%d", gofakeit.Uint8())}
				case "[]float":
					mapData[p.Field] = []string{fmt.Sprintf("%v", gofakeit.Float32()), fmt.Sprintf("%v", gofakeit.Float32()), fmt.Sprintf("%v", gofakeit.Float32()), fmt.Sprintf("%v", gofakeit.Float32())}
				case "[]Field":
					mapData[p.Field] = []string{`{"name":"first_name","function":"firstname"}`}
				default:
					t.Fatalf("Looking for %s but switch case doesnt have it", p.Type)
				}
			}
		}

		var statusCode int
		testRequest(&testRequestStruct{
			Testing:    t,
			Method:     "POST",
			Path:       "/" + field,
			Body:       mapData,
			StatusCode: &statusCode,
		})

		if statusCode != 200 {
			t.Fatalf("Was expecting 200 got %d", statusCode)
		}
	}
}

func TestPostLookupNoParams(t *testing.T) {
	var response string
	var statusCode int
	testRequest(&testRequestStruct{
		Testing:    t,
		Method:     "POST",
		Path:       "/firstname",
		Response:   &response,
		StatusCode: &statusCode,
	})

	if statusCode != 200 {
		t.Fatalf("Was expecting 200 got %d", statusCode)
	}

	if response == "" {
		t.Fatalf("Was expecting a string with value got empty")
	}
}

func TestPostLookupWithParams(t *testing.T) {
	var response string
	var statusCode int
	testRequest(&testRequestStruct{
		Testing: t,
		Method:  "POST",
		Path:    "/password",
		Body: map[string]any{
			"space":  true,
			"length": "500",
		},
		Response:   &response,
		StatusCode: &statusCode,
	})

	if statusCode != 200 {
		t.Fatalf("Was expecting 200 got %d", statusCode)
	}

	if response == "" {
		t.Fatalf("Was expecting a string with value got empty")
	}

	if len(response) != 500 {
		t.Fatalf("Was expecting a string length of 500 got %d", len(response))
	}

	if !strings.Contains(response, " ") {
		t.Fatal("Was expecting a space in the password and didnt get it")
	}
}

func TestPostLookupWithParamsArray(t *testing.T) {
	var response []string
	var statusCode int
	testRequest(&testRequestStruct{
		Testing: t,
		Method:  "POST",
		Path:    "/shufflestrings",
		Body: map[string]any{
			"strs": []string{"a", "b", "c", "d", "e", "f"},
		},
		Response:   &response,
		StatusCode: &statusCode,
	})

	if statusCode != 200 {
		t.Fatalf("Was expecting 200 got %d", statusCode)
	}

	if len(response) != 6 {
		t.Fatalf("Was expecting a array length of 6 got %d", len(response))
	}
}

func TestPostLookupWithLargeNumbers(t *testing.T) {
	// A number of a million or more must reach the function with its digits, not as 1e+06
	var response string
	var statusCode int
	testRequest(&testRequestStruct{
		Testing: t,
		Method:  "POST",
		Path:    "/number",
		Body: map[string]any{
			"min": 1000000,
			"max": 2000000,
		},
		Response:   &response,
		StatusCode: &statusCode,
	})

	if statusCode != 200 {
		t.Fatalf("Was expecting 200 got %d: %s", statusCode, response)
	}
	if n, err := strconv.Atoi(response); err != nil || n < 1000000 || n > 2000000 {
		t.Fatalf("Was expecting a number from 1000000 to 2000000 got %q", response)
	}

	// The same inside an array
	response = ""
	testRequest(&testRequestStruct{
		Testing: t,
		Method:  "POST",
		Path:    "/randomint",
		Body: map[string]any{
			"ints": []int{1000000, 2000000},
		},
		Response:   &response,
		StatusCode: &statusCode,
	})

	if statusCode != 200 {
		t.Fatalf("Was expecting 200 got %d: %s", statusCode, response)
	}
	if response != "1000000" && response != "2000000" {
		t.Fatalf("Was expecting 1000000 or 2000000 got %q", response)
	}

	// A whole number written as a float, like Python's json.dumps does, is still a whole number
	response = ""
	testRequest(&testRequestStruct{
		Testing:    t,
		Method:     "POST",
		Path:       "/number",
		Body:       `{"min":1.0,"max":10.0}`,
		Response:   &response,
		StatusCode: &statusCode,
	})

	if statusCode != 200 {
		t.Fatalf("Was expecting 200 got %d: %s", statusCode, response)
	}
	if n, err := strconv.Atoi(response); err != nil || n < 1 || n > 10 {
		t.Fatalf("Was expecting a number from 1 to 10 got %q", response)
	}
}

func TestPostLookupWithFieldObjects(t *testing.T) {
	// The fields of json, csv and xml are an array of objects
	for _, path := range []string{"/json", "/csv", "/xml"} {
		var response string
		var statusCode int
		testRequest(&testRequestStruct{
			Testing: t,
			Method:  "POST",
			Path:    path,
			Body: map[string]any{
				"rowcount": 2,
				"fields": []map[string]any{
					{"name": "first_name", "function": "firstname"},
					{"name": "age", "function": "number", "params": map[string]any{"min": 18, "max": 99}},
				},
			},
			Response:   &response,
			StatusCode: &statusCode,
		})

		if statusCode != 200 {
			t.Fatalf("%s: was expecting 200 got %d: %s", path, statusCode, response)
		}
	}

	// A null or an empty array is no value, the defaults are used
	var response string
	var statusCode int
	testRequest(&testRequestStruct{
		Testing:    t,
		Method:     "POST",
		Path:       "/number",
		Body:       `{"min":null,"max":[]}`,
		Response:   &response,
		StatusCode: &statusCode,
	})

	if statusCode != 200 {
		t.Fatalf("Was expecting 200 got %d: %s", statusCode, response)
	}
}

func TestPostLookupWithNullInArray(t *testing.T) {
	// A null inside an array is skipped, it used to panic the handler
	var response string
	var statusCode int
	testRequest(&testRequestStruct{
		Testing:    t,
		Method:     "POST",
		Path:       "/randomint",
		Body:       `{"ints":[null,7,null]}`,
		Response:   &response,
		StatusCode: &statusCode,
	})

	if statusCode != 200 || response != "7" {
		t.Fatalf("Was expecting 200 and 7 got %d: %s", statusCode, response)
	}

	// An array of only nulls is no value, the defaults are used
	response = ""
	testRequest(&testRequestStruct{
		Testing:    t,
		Method:     "POST",
		Path:       "/number",
		Body:       `{"min":[null],"max":[null]}`,
		Response:   &response,
		StatusCode: &statusCode,
	})

	if statusCode != 200 {
		t.Fatalf("Was expecting 200 got %d: %s", statusCode, response)
	}
}

func TestPostFieldParamWithoutValue(t *testing.T) {
	// A param of a field that is null, [null] or [] is no value, the default is used.
	// It used to panic the handler and the client got no response.
	for _, min := range []string{`null`, `[null]`, `[]`} {
		var response string
		var statusCode int
		testRequest(&testRequestStruct{
			Testing:    t,
			Method:     "POST",
			Path:       "/json",
			Body:       `{"rowcount":1,"fields":[{"name":"n","function":"number","params":{"min":` + min + `,"max":5}}]}`,
			Response:   &response,
			StatusCode: &statusCode,
		})

		if statusCode != 200 {
			t.Fatalf("min %s: was expecting 200 got %d: %s", min, statusCode, response)
		}
	}
}
