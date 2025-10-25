package tests

import (
	"testing"

	"github.com/digvijay-tech/envconfig/internal"
)

func TestPreprocess(t *testing.T) {
	testData := `
# this comment should be removed
one=1
two="Two"
isOkay = true
// should be removed
NaN = 5
NO_CAP= no cap
alllowercase =abcdepg
wrapped_in_double_qoutes="hello world!"
wrappedInSingleQoutes = 'hello world'
_=underscore
this line should be removed
### should be removed
five5 = [1,2,3,4,5]
empty = 
Empty=
spaces_without_qoutes = hello world !
`
	expected := []struct {
		key string
		val string
	}{
		{key: "one", val: "1"},
		{key: "two", val: "Two"},
		{key: "isOkay", val: "true"},
		{key: "NaN", val: "5"},
		{key: "NO_CAP", val: "no cap"},
		{key: "alllowercase", val: "abcdepg"},
		{key: "wrapped_in_double_qoutes", val: "hello world!"},
		{key: "wrappedInSingleQoutes", val: "hello world"},
		{key: "_", val: "underscore"},
		{key: "five5", val: "[1,2,3,4,5]"},
		{key: "empty", val: ""},
		{key: "Empty", val: ""},
		{key: "spaces_without_qoutes", val: "hello world !"},
	}

	pairs := internal.Preprocess(testData)

	for _, v := range expected {
		value, ok := pairs[v.key]
		if !ok {
			t.Fatalf("expected key %s is not in pairs\n", v.key)
		}

		if value != v.val {
			t.Fatalf("expected value %s but got %s\n", v.val, value)
		}
	}
}
