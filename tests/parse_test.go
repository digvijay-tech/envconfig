package tests

import (
	"testing"

	"github.com/digvijay-tech/envconfig/internal"
)

func TestParse(t *testing.T) {
	pairs := map[string]string{
		"name":                "john doe",
		"Age":                 "50",
		"TITLE":               "dr.",
		"IS_ENGINEER":         "false",
		"balance":             "40.03",
		"CURRENCY":            "GBP",
		"_id":                 "ad9332dd-6138-46ac-8949-f74e84fcf460",
		"maxDrivingSpeedInKm": "-20",
	}

	type Data struct {
		Name                 string  `envconfig:"name"`
		Age                  uint    `envconfig:"Age"`
		Title                string  `envconfig:"TITLE"`
		IsEngineer           bool    `envconfig:"IS_ENGINEER"`
		Balance              float64 `envconfig:"balance"`
		Currency             string  `envconfig:"CURRENCY"`
		ID                   string  `envconfig:"_id"`
		MaxSpeedDrivingSpeed int     `envconfig:"maxDrivingSpeedInKm"`
	}

	_, err := internal.Parse(pairs, &Data{})
	if err != nil {
		t.Fatal(err)
	}
}
