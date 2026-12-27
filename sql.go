package gofakeit

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

type SQLOptions struct {
	Table  string  `json:"table" xml:"table" fake:"{randomstring:[users,people,customers,orders,products]}"` // Table name we are inserting into
	Count  int     `json:"count" xml:"count" fake:"{number:1,10}"`                                           // How many entries (tuples) we're generating
	Fields []Field `json:"fields" xml:"fields" fake:"{fields}"`                                              // The fields to be generated
}

// SQL generates INSERT statements for the given table and fields.
// A nil SQLOptions returns randomly structured SQL.
func SQL(so *SQLOptions) (string, error) { return sqlFunc(GlobalFaker, so) }

// SQL generates INSERT statements for the given table and fields.
// A nil SQLOptions returns randomly structured SQL.
func (f *Faker) SQL(so *SQLOptions) (string, error) { return sqlFunc(f, so) }

func sqlFunc(f *Faker, so *SQLOptions) (string, error) {
	if so == nil {
		// We didn't get a SQLOptions, so create a new random one
		err := f.Struct(&so)
		if err != nil {
			return "", err
		}
	}

	if so.Table == "" {
		return "", errors.New("must provide table name to generate SQL")
	}
	if len(so.Fields) <= 0 {
		return "", errors.New(("must pass fields in order to generate SQL queries"))
	}
	if so.Count <= 0 {
		return "", errors.New("must have entry count")
	}

	// Look up each function once instead of once for every row. Autoincrement has no lookup.
	funcInfos := make([]*Info, len(so.Fields))
	for i, field := range so.Fields {
		if field.Function == "autoincrement" {
			continue
		}
		funcInfos[i] = GetFuncLookup(field.Function)
		if funcInfos[i] == nil {
			return "", errors.New("invalid function, " + field.Function + " does not exist")
		}
	}

	var sb strings.Builder
	sb.WriteString("INSERT INTO ")
	sb.WriteString(so.Table)
	sb.WriteString(" (")
	for i, field := range so.Fields {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(field.Name)
	}
	sb.WriteString(") VALUES ")

	var num [20]byte
	for i := 0; i < so.Count; i++ {
		// Rows are about the same length, so after the first one there is room made for the rest
		if i == 1 {
			sb.Grow(sb.Len() * (so.Count - 1))
		}

		sb.WriteByte('(')
		for ii := range so.Fields {
			if ii > 0 {
				sb.WriteString(", ")
			}

			// If autoincrement, add based upon loop
			funcInfo := funcInfos[ii]
			if funcInfo == nil {
				sb.Write(strconv.AppendInt(num[:0], int64(i+1), 10))
				continue
			}

			// Generate the value
			val, err := funcInfo.Generate(f, &so.Fields[ii].Params, funcInfo)
			if err != nil {
				return "", err
			}

			// Write the value as the proper SQL type
			if err := sqlWriteValue(&sb, funcInfo.Output, val); err != nil {
				return "", err
			}
		}

		// If its the last value, we need to close the value
		if i == so.Count-1 {
			sb.WriteString(");")
		} else {
			sb.WriteString("),")
		}
	}

	return sb.String(), nil
}

// sqlWriteValue writes a value as the proper SQL type. Strings, bytes and times are quoted.
// Slices, maps and structs are written as quoted json, the same as in csv.
func sqlWriteValue(sb *strings.Builder, t string, val any) error {
	if tm, ok := val.(time.Time); ok {
		var buf [64]byte
		sb.WriteByte('\'')
		sb.Write(tm.AppendFormat(buf[:0], time.RFC3339Nano))
		sb.WriteByte('\'')
		return nil
	}

	switch t {
	case "string":
		if s, ok := val.(string); ok {
			sqlWriteQuoted(sb, s)
		} else {
			sqlWriteQuoted(sb, fmt.Sprint(val))
		}
	case "[]byte":
		if b, ok := val.([]byte); ok {
			sqlWriteQuoted(sb, string(b))
		} else {
			sqlWriteQuoted(sb, fmt.Sprintf("%s", val))
		}
	default:
		value, err := fieldValue(val)
		if err != nil {
			return err
		}
		switch reflect.ValueOf(value).Kind() {
		case reflect.String:
			sqlWriteQuoted(sb, fmt.Sprint(value))
		case reflect.Struct, reflect.Pointer, reflect.Map, reflect.Slice:
			b, err := json.Marshal(value)
			if err != nil {
				return err
			}
			sqlWriteQuoted(sb, string(b))
		default:
			fmt.Fprint(sb, value)
		}
	}
	return nil
}

// sqlWriteQuoted writes a string between single quotes, a single quote inside it is written twice
func sqlWriteQuoted(sb *strings.Builder, s string) {
	sb.WriteByte('\'')
	for {
		i := strings.IndexByte(s, '\'')
		if i < 0 {
			break
		}
		sb.WriteString(s[:i+1])
		sb.WriteByte('\'')
		s = s[i+1:]
	}
	sb.WriteString(s)
	sb.WriteByte('\'')
}

func addDatabaseSQLLookup() {
	AddFuncLookup("sql", Info{
		Display:     "SQL",
		Category:    "database",
		Description: "Command in SQL used to add new data records into a database table",
		Example: `INSERT INTO people 
	(id, first_name, price, age, created_at) 
VALUES 
	(1, 'Markus', 804.92, 21, '1937-01-30 07:58:01'),
	(2, 'Santino', 235.13, 40, '1964-07-07 22:25:40');`,
		Output:      "string",
		ContentType: "application/sql",
		Aliases: []string{
			"insert command", "database query", "sql statement", "record insert", "data query",
		},
		Keywords: []string{
			"database", "insert", "command", "records", "table", "tuples", "rows", "data", "values", "query",
		},
		Params: []Param{
			{Field: "table", Display: "Table", Type: "string", Description: "Name of the table to insert into"},
			{Field: "count", Display: "Count", Type: "int", Default: "100", Description: "Number of inserts to generate"},
			{Field: "fields", Display: "Fields", Type: "[]Field", Description: "Fields containing key name and function to run in json format"},
		},
		Generate: func(f *Faker, m *MapParams, info *Info) (any, error) {
			so := SQLOptions{}

			table, err := info.GetString(m, "table")
			if err != nil {
				return nil, err
			}
			so.Table = table

			count, err := info.GetInt(m, "count")
			if err != nil {
				return nil, err
			}
			so.Count = count

			fieldsStr, err := info.GetStringArray(m, "fields")
			if err != nil {
				return nil, err
			}

			// Check to make sure fields has length
			if len(fieldsStr) > 0 {
				so.Fields = make([]Field, len(fieldsStr))

				for i, f := range fieldsStr {
					// Unmarshal fields string into fields array
					err = json.Unmarshal([]byte(f), &so.Fields[i])
					if err != nil {
						return nil, err
					}
				}
			}

			return sqlFunc(f, &so)
		},
	})

}
