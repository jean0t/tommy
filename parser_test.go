package tommy

import (
	"reflect"
	"testing"
)

func TestParser(t *testing.T) {
	input := `name = "john"
age = 22

[profession]
experience = 4
wage = 8900.56

[relationships]
wife = "amanda"
children = ["james", "peter"]
`

	var tests = []struct {
		title    string
		section  string
		key      string
		expected any
	}{
		{
			title:    "Testing global string",
			section:  "",
			key:      "name",
			expected: "john",
		},
		{
			title:    "Testing global number",
			section:  "",
			key:      "age",
			expected: float64(22),
		},
		{
			title:    "Testing section number",
			section:  "profession",
			key:      "experience",
			expected: float64(4),
		},
		{
			title:    "Testing section float",
			section:  "profession",
			key:      "wage",
			expected: float64(8900.56),
		},
		{
			title:    "Testing section string",
			section:  "relationships",
			key:      "wife",
			expected: "amanda",
		},
		{
			title:    "Testing string list",
			section:  "relationships",
			key:      "children",
			expected: []string{"james", "peter"},
		},
	}

	result, err := Parse(input)
	if err != nil {
		t.Fatalf("Parse() failed: %v", err)
	}

	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			value, exists := result[tt.section][tt.key]
			if !exists {
				t.Fatalf("Key '%s' not found in section '%s'", tt.key, tt.section)
			}

			if !reflect.DeepEqual(value, tt.expected) {
				t.Errorf("Value mismatch for key '%s':\nexpected: %+v (%T)\nreceived: %+v (%T)",
					tt.key, tt.expected, tt.expected, value, value)
			}
		})
	}
}
