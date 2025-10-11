package main

import "github.com/digvijay-tech/envconfig/internal"

func main() {
	options := internal.EnvOptions{
		FileName: ".env",
	}
	internal.GetAll(&options)
}
