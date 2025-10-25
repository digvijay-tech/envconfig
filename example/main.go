package main

import (
	"fmt"
	"log"

	"github.com/digvijay-tech/envconfig"
)

func main() {
	type Person struct {
		Name         string  `envconfig:"NAME"`
		Age          uint8   `envconfig:"AGE"`
		IsEngineer   bool    `envconfig:"isEngineer"`
		TotalGHStars float32 `envconfig:"github_stars"` // 1.7k
	}

	opts := envconfig.EnvOptions[Person]{
		FileName: ".env.example",    // if not provided default name is .env
		FilePath: "./examples/envs", // if not provided default path is cwd
		Schema:   &Person{},
	}

	person, err := envconfig.Configure(opts)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Name:", person.Name)
	fmt.Println("Age:", person.Age)
	fmt.Println("Stars:", person.TotalGHStars)

	if person.IsEngineer {
		fmt.Printf("%s is an engineer.\n", person.Name)
	}
}
