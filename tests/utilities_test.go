package tests

import (
	"testing"

	"github.com/digvijay-tech/envconfig/internal"
)

func TestParseEnvLine(t *testing.T) {
	type testCase struct {
		input, expected string
	}

	cases := []testCase{
		{
			input:    "# just a comment..",
			expected: "",
		},
		{
			input:    "x = 10 # comment..",
			expected: "x=\"10\"",
		},
		{
			input:    "foo= '### xyz'",
			expected: "foo=\"### xyz\"",
		},
		{
			input:    "#",
			expected: "",
		},
		{
			input:    "x=10 # comment",
			expected: "x=\"10\"",
		},
		{
			input:    "x	= 10 	# comment",
			expected: "x=\"10\"",
		},
		{
			input:    "# comment x=10",
			expected: "",
		},
		{
			input:    "x = \"qwerty#uiop[]\"",
			expected: "x=\"qwerty#uiop[]\"",
		},
		{
			input:    "x = \"qwerty#uiop[]2\"",
			expected: "x=\"qwerty#uiop[]2\"",
		},
		{
			input:    "key=value # comment",
			expected: "key=\"value\"",
		},
		{
			input:    "key=\"value # not a comment\" # proper comment",
			expected: "key=\"value # not a comment\"",
		},
		{
			input:    "key=\"value\" # not a comment # proper comment",
			expected: "key=\"value\"",
		},
		{
			input:    "# full line comment",
			expected: "",
		},
		{
			input:    "key=val",
			expected: "key=\"val\"",
		},
		{
			input:    "key=\"value with \\\"#escaped\\\" sharp\" # comment",
			expected: "key=\"value with \\\"#escaped\\\" sharp\"",
		},
		{
			input:    "key='val\\\augcja'",
			expected: "key=\"val\\\augcja\"",
		},
		{
			input:    "key=\"val\\\augcja\"",
			expected: "key=\"val\\\augcja\"",
		},
		{
			input:    "key=\"x#y\" # sdnfl",
			expected: "key=\"x#y\"",
		},
	}

	for _, c := range cases {
		result := internal.ParseEnvLine(c.input)

		if result != c.expected {
			t.Fatalf("expected %s, got %s", c.expected, result)
		}
	}
}
