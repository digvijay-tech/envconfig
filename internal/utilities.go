package internal

import (
	"errors"
	"log"
	"os"
	"strings"
)

// Returns the current working directory path or exit with an error if retrieval fails.
func GetRootDir() string {
	path, err := os.Getwd()

	if err != nil {
		log.Fatalln(err)
	}

	return path
}

// Returns true if the `.env` file exists at the given path, otherwise returns false.
// Crashes with an error if the path is an empty string or if any error other than `ErrNotExist` is encountered while checking for the file.
func DotEnvExistAtPath(path string) bool {
	if strings.TrimSpace(path) == "" {
		log.Fatalln("path cannot be empty")
	}

	path = strings.TrimSuffix(path, "/")

	fileInfo, err := os.Stat(path + "/.env")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false
		}

		log.Fatalln(err)
	}

	return !fileInfo.IsDir()
}
