package internal

import (
	"fmt"
	"strings"
)

type EnvOptions struct {
	FileName string
	FilePath string
}

func Configure(opts *EnvOptions) {
	rootPath := getRootDir()

	options := EnvOptions{
		FileName: ".env",
		FilePath: rootPath,
	}

	// override default options
	if opts != nil {
		if opts.FileName != "" {
			options.FileName = opts.FileName
		}

		if opts.FilePath != "" {
			options.FilePath = opts.FilePath
		}
	}

	fmt.Println(options)

	// read file, remove comments, empty lines, invalid keys and qoutes wrapping
	fileContent := readFile(options.FilePath + "/" + options.FileName)

	pairs := Preprocess(fileContent)
	fmt.Println(pairs)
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
