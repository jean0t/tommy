package tommy

import (
	"fmt"
	"strings"
	"unicode"
)

type TokenType int

const (
	TOKEN_EOF        TokenType = iota
	TOKEN_LBRACKET             // [
	TOKEN_RBRACKET             // ]
	TOKEN_EQUALS               // =
	TOKEN_COMMA                // ,
	TOKEN_STRING               // "value"
	TOKEN_NUMBER               // 123 or 10.0 or -11
	TOKEN_IDENTIFIER           // key_name
	TOKEN_NEWLINE
)

type token struct {
	Value  string
	Type   TokenType
	Line   int
	Column int
}

type lexer struct {
	input  string
	pos    int
	line   int
	column int
}

func newLexer(input string) *lexer {
	return &lexer{
		input:  input,
		pos:    0,
		line:   1,
		column: 1,
	}
}

func (l *lexer) nextToken() (token, error) {
	l.skipWhitespace()

	if l.pos >= len(l.input) {
		return token{Type: TOKEN_EOF, Line: l.line, Column: l.column}, nil
	}

	var (
		ch  rune = l.current()
		tok token
	)
	if ch == '#' {
		l.skipComment()
		return l.nextToken()
	}

	tok = token{Line: l.line, Column: l.column}
	switch ch {
	case '[':
		tok.Type = TOKEN_LBRACKET
		tok.Value = "["
		l.advance()

	case ']':
		tok.Type = TOKEN_RBRACKET
		tok.Value = "]"
		l.advance()

	case '=':
		tok.Type = TOKEN_EQUALS
		tok.Value = "="
		l.advance()

	case ',':
		tok.Type = TOKEN_COMMA
		tok.Value = ","
		l.advance()

	case '\n':
		tok.Type = TOKEN_NEWLINE
		tok.Value = "\n"
		l.advance()
		l.line++
		l.column = 1
		return tok, nil

	case '"':
		return l.readString()

	default:
		if unicode.IsDigit(ch) || (ch == '-' && unicode.IsDigit(l.peek())) {
			return l.readNumber()
		} else if unicode.IsLetter(ch) || ch == '_' {
			return l.readIdentifier()
		} else {
			return tok, fmt.Errorf("unexpected character %c at line %d , column %d", ch, l.line, l.column)
		}
	}

	return tok, nil
}

func (l *lexer) advance() {
	if l.pos < len(l.input) {
		l.pos++
		l.column++
	}
}

func (l *lexer) current() rune {
	return rune(l.input[l.pos])
}

func (l *lexer) peek() rune {
	if l.pos+1 >= len(l.input) {
		return rune(0)
	}

	return rune(l.input[l.pos+1])
}

func (l *lexer) skipWhitespace() {
	var ch rune
	for l.pos < len(l.input) {
		ch = l.current()
		if ch == ' ' || ch == '\t' || ch == '\r' {
			l.advance()
		} else {
			break
		}
	}
}

func (l *lexer) skipComment() {
	for l.pos < len(l.input) && l.input[l.pos] != '\n' {
		l.advance()
	}
}

func (l *lexer) readString() (token, error) {
	var (
		tok   token = token{Type: TOKEN_STRING, Line: l.line, Column: l.column}
		start int   = l.pos + 1 // add 1 to skip the first quotes
	)
	l.advance()

	for l.pos < len(l.input) && l.current() != '"' {
		if l.current() == '\n' {
			return tok, fmt.Errorf("unterminated string at line %d", l.line)
		}
		l.advance()
	}

	if l.pos >= len(l.input) {
		return tok, fmt.Errorf("unterminated string at line %d", l.line)
	}

	tok.Value = strings.Clone(l.input[start:l.pos])
	l.advance() // skip closing quotes
	return tok, nil
}

func (l *lexer) readNumber() (token, error) {
	var (
		tok   token = token{Type: TOKEN_NUMBER, Line: l.line, Column: l.column}
		start int   = l.pos
	)

	if l.current() == '-' {
		l.advance()
	}

	for l.pos < len(l.input) && (unicode.IsDigit(l.current()) || l.current() == '.') {
		l.advance()
	}

	tok.Value = strings.Clone(l.input[start:l.pos])
	return tok, nil
}

func (l *lexer) readIdentifier() (token, error) {
	var (
		tok   token = token{Type: TOKEN_IDENTIFIER, Line: l.line, Column: l.column}
		start int   = l.pos
		ch    rune
	)

	for l.pos < len(l.input) {
		ch = l.current()
		if unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == '_' || ch == '.' {
			l.advance()
		} else {
			break
		}
	}

	tok.Value = strings.Clone(l.input[start:l.pos])
	return tok, nil
}
