package tests

import (
	"testing"

	"github.com/digvijay-tech/envconfig/internal"
)

func TestGetAll(t *testing.T) {
	variables := internal.GetAll(&internal.EnvOptions{
		FileName: ".env.test",
	})

	cases := []struct {
		key string
		val string
	}{
		{key: "foo", val: "\"bar\""},
		{key: "integer", val: "\"-17\""},
		{key: "unsignedInteger", val: "\"17\""},
		{key: "truthy", val: "\"true\""},
		{key: "falsy", val: "\"false\""},
		{key: "zero", val: "\"0\""},
		{key: "list", val: "\"one,two,three,four,five,six,seven-eight,nine_ten,zero\""},
		{key: "secretKey", val: "\"qwertyuiop[12#]1212##nkbdaqui3hmaxa.zx/as,di3j2r\""},
		{key: "message", val: "\"Testing envconfig functions..\""},
	}

	for _, c := range cases {
		result := variables[c.key]
		if result != c.val {
			t.Fatalf("expected %s, got %s for key: '%s'\n", c.val, result, c.key)
		}
	}
}
