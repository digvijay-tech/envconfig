package internal

import (
	"log"
	"os"
	"regexp"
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
