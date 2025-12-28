package tommy

import (
	"reflect"
	"testing"
)

func TestLexer(t *testing.T) {
	var tests = []struct {
		title    string
		advance  int
		input    string
		expected token
	}{
		{
			title:    "Testing nextToken function",
			advance:  1,
			input:    "[test]",
			expected: token{Value: "[", Type: TOKEN_LBRACKET, Line: 1, Column: 1},
		},
		{
			title:    "Testing token in the middle",
			advance:  2,
			input:    "[test]",
			expected: token{Value: "test", Type: TOKEN_IDENTIFIER, Line: 1, Column: 2},
		},
		{
			title:    "Testing new line token",
			advance:  4,
			input:    "[test]\nname = \"john\"",
			expected: token{Value: "\n", Type: TOKEN_NEWLINE, Line: 1, Column: 7},
		},
		{
			title:    "Testing identifier after new line",
			advance:  5,
			input:    "[test]\nname = \"john\"",
			expected: token{Value: "name", Type: TOKEN_IDENTIFIER, Line: 2, Column: 1},
		},
		{
			title:    "Testing skipWhitespace",
			advance:  6,
			input:    "[test]\nname = \"john\"",
			expected: token{Value: "=", Type: TOKEN_EQUALS, Line: 2, Column: 6},
		},
		{
			title:    "Testing skip comments",
			advance:  6,
			input:    "[test] # this is just a new element\nname = \"john\"",
			expected: token{Value: "=", Type: TOKEN_EQUALS, Line: 2, Column: 6},
		},
		{
			title:    "Testing end of file",
			advance:  4,
			input:    "[test]",
			expected: token{Value: "", Type: TOKEN_EOF, Line: 1, Column: 7},
		},
	}

	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			var (
				lexer *lexer
				tok   token
				err   error
			)
			lexer = newLexer(tt.input)
			if lexer == nil {
				t.Fatal("Lexer couldn't be initialized")
			}

			for i := 0; i < tt.advance; i++ {
				tok, err = lexer.nextToken()
				if err != nil {
					t.Fatal("nextToken failed")
				}
			}
			if !reflect.DeepEqual(tok, tt.expected) {
				t.Errorf("Token '%v' wasn't parsed correctly, expected: %+v, received %+v", tt.expected.Value, tok, tt.expected)
			}
		})
	}

}
