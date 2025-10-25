package main

import (
	"fmt"
	"log"

	"github.com/digvijay-tech/envconfig"
)

func main() {
	type Person struct {
		Name       string  `envconfig:"NAME"`
		Age        uint8   `envconfig:"AGE"`
		IsEngineer bool    `envconfig:"isEngineer"`
		Height     float32 `envconfig:"height"`
	}

	opts := envconfig.EnvOptions[Person]{
		FileName: ".env",
		FilePath: "../",
		Schema:   &Person{},
	}

	person, err := envconfig.Configure(opts)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(person.Name)
	fmt.Println("age", person.Age)
	fmt.Println("height", person.Height)

	if person.IsEngineer {
		fmt.Printf("%s is an engineer\n", person.Name)
	}
}
