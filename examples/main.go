package main

import "github.com/digvijay-tech/envconfig"

func main() {
	opts := envconfig.EnvOptions{
		FileName: ".env",
		FilePath: "../",
	}

	envconfig.Configure(&opts)
}
