package main
import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			// single word, no whitespace to split on
			input:    "hello",
			expected: []string{"hello"},
		},
		{
			// lowercasing
			input:    "HeLLo WORLD",
			expected: []string{"hello", "world"},
		},
		{
			// single space between words
			input:    "the quick brown fox",
			expected: []string{"the", "quick", "brown", "fox"},
		},
		{
			// multiple consecutive spaces
			input:    "a     b      c",
			expected: []string{"a", "b", "c"},
		},
		{
			// tabs and newlines count as whitespace
			input:    "hello\tworld\nfoo\r\nbar",
			expected: []string{"hello", "world", "foo", "bar"},
		},
		{
			// leading/trailing mixed whitespace
			input:    "\t\n  hello world \n\t",
			expected: []string{"hello", "world"},
		},
		{
			// empty input
			input:    "",
			expected: []string{},
		},
		{
			// whitespace only
			input:    "   \t\n  ",
			expected: []string{},
		},
		{
			// punctuation is not stripped, only whitespace splits
			input:    "Hello, World!",
			expected: []string{"hello,", "world!"},
		},
		{
			// numbers and symbols pass through untouched
			input:    "Go 1.22 is OUT",
			expected: []string{"go", "1.22", "is", "out"},
		},
		{
			// non-ASCII letters should lowercase too
			input:    "ÉCOLE Über",
			expected: []string{"école", "über"},
		},
		{
			// non-breaking space (U+00A0) is Unicode whitespace
			input:    "hello\u00a0world",
			expected: []string{"hello", "world"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Error: Expected: %v, Actual: %v", c.expected, actual)
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Error: Expected: %v, Actual: %v", expectedWord, word)
				t.FailNow()
			}			
		}
	}
}