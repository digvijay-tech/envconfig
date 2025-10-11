package internal

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
)

/*
Returns the current working directory path or exit with an error if retrieval fails.
*/
func getRootDir() string {
	path, err := os.Getwd()

	if err != nil {
		log.Fatalln(err.Error())
	}

	return path
}

/*
Returns the file content read as string. If file is not there or READ operation fails fore any reason,
this function will exit with an error.
*/
func readFile(fullpath string) string {
	bytes, err := os.ReadFile(fullpath)
	if err != nil {
		log.Fatalln(err.Error())
	}

	return string(bytes)
}

func isValidEnvKey(key string) bool {
	pattern := `^[A-Za-z_][A-Za-z0-9_]*$`
	re := regexp.MustCompile(pattern)

	return re.MatchString(key)
}

func isValidEnvValue(value string) bool {
	pattern := `^\s*(?:(?:"(?:\\.|[^"\\])*")|(?:'(?:\\.|[^'\\])*')|(?:[^\s#][^\s#]*))?(?:\s+#.*)?$`
	re := regexp.MustCompile(pattern)

	return re.MatchString(value)
}

func ParseEnvLine(line string) string {
	line = strings.TrimSpace(line)

	// remove empty lines
	if line == "" {
		return ""
	}

	// remove lines with only comments
	if strings.HasPrefix(line, "#") {
		return ""
	}

	parts := strings.SplitN(line, "=", 2)
	if len(parts) != 2 {
		log.Fatalf("invalid .env value '%s'\n", line)
	}

	key, value := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])

	if key == "" {
		log.Fatalln("missing key")
	}

	if !isValidEnvKey(key) {
		log.Fatalf("invalid .env key '%s'\n", key)
	}

	if !isValidEnvValue(value) {
		log.Fatalf("invalid .env value '%s'\n", value)
	}

	// Remove inline comments (only if '#' is outside quotes and preceded by whitespace)
	inDoubleQuote := false
	inSingleQuote := false
	escaped := false

	for i := 0; i < len(value); i++ {
		ch := value[i]

		if escaped {
			escaped = false
			continue
		}

		if ch == '\\' {
			escaped = true
			continue
		}

		if ch == '"' && !inSingleQuote {
			inDoubleQuote = !inDoubleQuote
		} else if ch == '\'' && !inDoubleQuote {
			inSingleQuote = !inSingleQuote
		} else if ch == '#' && !inDoubleQuote && !inSingleQuote {
			// Check if preceded by whitespace
			if i > 0 && (value[i-1] == ' ' || value[i-1] == '\t') {
				value = strings.TrimRight(value[:i], " \t")
				break
			}
		}
	}

	if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
		value = strings.TrimPrefix(value, "\"")
		value = strings.TrimSuffix(value, "\"")
	}

	if strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'") {
		value = strings.TrimPrefix(value, "'")
		value = strings.TrimSuffix(value, "'")
	}

	return fmt.Sprintf("%s=\"%s\"", key, value)
}
