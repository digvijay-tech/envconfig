package internal

import (
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
)

type EnvOptions[T any] struct {
	FileName string
	FilePath string
	Schema   *T
}

func Configure[T any](opts EnvOptions[T]) (T, error) {
	rootPath := getRootDir()

	options := EnvOptions[T]{
		FileName: ".env",
		FilePath: rootPath,
		Schema:   opts.Schema,
	}

	// override default options
	if opts.FileName != "" {
		options.FileName = opts.FileName
	}

	if opts.FilePath != "" {
		options.FilePath = opts.FilePath
	}

	// read file, remove comments, empty lines, invalid keys and qoutes wrapping
	fileContent := readFile(options.FilePath + "/" + options.FileName)

	pairs := Preprocess(fileContent)

	// load .env variables into environment
	for k, v := range pairs {
		os.Setenv(k, v)
	}

	result, err := Parse(pairs, options.Schema)
	return *result, err
}

/*
Reads raw file content line by line, removes empty lines and comment lines (starting with '#'),
skips entries with invalid keys, and returns the processed key/value pairs as a map[string]string
*/
func Preprocess(rawContent string) map[string]string {
	lines := strings.Split(rawContent, "\n")
	var pairs = make(map[string]string, 0)

	for _, line := range lines {
		cleanLine := strings.TrimSpace(line)

		// remove empty lines, comments and lines without assignment operator
		if cleanLine == "" || strings.HasPrefix(cleanLine, "#") || !strings.Contains(cleanLine, "=") {
			continue
		}

		// validate key
		parts := strings.SplitN(cleanLine, "=", 2)
		key, val := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])

		if !isValidEnvKey(key) {
			fmt.Println("remove", key)
			continue
		}

		if strings.HasPrefix(val, "\"") && strings.HasSuffix(val, "\"") {
			val = strings.TrimPrefix(val, "\"")
			val = strings.TrimSuffix(val, "\"")
		} else if strings.HasPrefix(val, "'") && strings.HasSuffix(val, "'") {
			val = strings.TrimPrefix(val, "'")
			val = strings.TrimSuffix(val, "'")
		}

		pairs[key] = val
	}

	return pairs
}

/*
Parse maps key/value pairs into schema (a non-nil pointer to a struct).
Fields must use `envconfig` tags. Supports string, int, uint, float and bool.
Returns the populated schema or an error.
*/
func Parse[T any](pairs map[string]string, schema T) (T, error) {
	// schema must be a pointer to a struct so fields are addressable/settable
	rv := reflect.ValueOf(schema)
	if !rv.IsValid() || rv.Kind() != reflect.Ptr || rv.IsNil() || rv.Elem().Kind() != reflect.Struct {
		var zero T
		return zero, fmt.Errorf("schema must be a non-nil pointer to a struct, e.g. &MyStruct{}")
	}

	resultValue := reflect.ValueOf(schema).Elem()
	resultType := resultValue.Type()

	for i := 0; i < resultValue.NumField(); i++ {
		field := resultType.Field(i)
		value := resultValue.Field(i)

		str, ok := pairs[field.Tag.Get("envconfig")]
		if !ok {
			var zero T
			return zero, fmt.Errorf("%s not found in env file", field.Tag.Get("envconfig"))
		}

		switch value.Kind() {
		case reflect.String:
			value.SetString(str)
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			u, err := strconv.ParseUint(str, 10, 64)
			if err != nil {
				var zero T
				return zero, err
			}

			value.SetUint(u)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			n, err := strconv.ParseInt(str, 10, 64)
			if err != nil {
				var zero T
				return zero, err
			}

			value.SetInt(n)
		case reflect.Float32, reflect.Float64:
			f, err := strconv.ParseFloat(str, 64)
			if err != nil {
				var zero T
				return zero, err
			}

			value.SetFloat(f)
		case reflect.Bool:
			b, err := strconv.ParseBool(str)
			if err != nil {
				var zero T
				return zero, err
			}

			value.SetBool(b)
		default:
			var zero T
			return zero, fmt.Errorf("unsupported type: %s", value.Kind())
		}
	}

	return schema, nil
}
