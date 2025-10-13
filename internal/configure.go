package internal

import (
	"log"
	"strings"
)

type EnvOptions struct {
	FileName string
	FilePath string
}

// GetAll reads environment variables from a file (default: ".env" in CWD) and returns them as key-value pairs.
func GetAll(opts *EnvOptions) map[string]string {
	rootPath := getRootDir()
	defaultName := ".env"

	// default options
	if opts == nil {
		opts = &EnvOptions{
			FileName: defaultName,
			FilePath: rootPath,
		}
	}

	if strings.TrimSpace(opts.FilePath) == "" {
		opts.FilePath = rootPath
	}

	if strings.TrimSpace(opts.FileName) == "" {
		opts.FileName = defaultName
	}

	rawText := readFile(strings.TrimSuffix(opts.FilePath, "/") + "/" + opts.FileName)

	lines := strings.Split(rawText, "\n")
	var pairs []string
	for _, line := range lines {
		parsedLine := ParseEnvLine(line)

		if strings.TrimSpace(parsedLine) != "" {
			pairs = append(pairs, parsedLine)
		}
	}

	envMap := make(map[string]string, 0)
	for _, pair := range pairs {
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) != 2 {
			log.Fatalf("invalid .env pair %s", pair)
		}

		envMap[parts[0]] = parts[1]
	}

	return envMap
}
