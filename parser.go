package tommy

import (
	"fmt"
	"math"
	"strconv"
)

// section will be empty for global variables like ParsedToml[""][name] = "John"
type ParsedToml map[string]map[string]any // ParsedToml[section][key] = value
type storage map[string]any

type parser struct {
	currentToken token
	peekToken    token
	lexer        *lexer
}

func newParser(input string) (*parser, error) {
	var (
		p   *parser = &parser{lexer: newLexer(input)}
		err error
	)
	if err = p.nextToken(); err != nil {
		p = nil
		return nil, err
	}

	if err = p.nextToken(); err != nil {
		p = nil
		return nil, err
	}

	return p, nil
}

func (p *parser) nextToken() error {
	var (
		tok token
		err error
	)
	p.currentToken = p.peekToken
	tok, err = p.lexer.nextToken()
	if err != nil {
		return err
	}
	p.peekToken = tok
	return nil
}

func (p *parser) parse() (ParsedToml, error) {
	var (
		result     ParsedToml = make(ParsedToml)
		curSection string     = ""
		err        error
	)
	result[curSection] = make(storage)

	for p.currentToken.Type != TOKEN_EOF {
		// we will skip all newlines
		if p.currentToken.Type == TOKEN_NEWLINE {
			if err = p.nextToken(); err != nil {
				return nil, err
			}
			continue
		}

		// parse section header
		if p.currentToken.Type == TOKEN_LBRACKET {
			var section string
			section, err = p.parseSection()
			if err != nil {
				return nil, err
			}
			curSection = section
			if result[curSection] == nil {
				result[curSection] = make(storage)
			}

			continue
		}

		if p.currentToken.Type == TOKEN_IDENTIFIER {
			var (
				key   string
				value any
			)
			key, value, err = p.parseKeyValue()
			if err != nil {
				return nil, err
			}

			result[curSection][key] = value
			continue
		}

		// if the continue wasnt reached, it means none of the ifs were reached
		return nil, fmt.Errorf("unexpected token %v at line %d", p.currentToken.Type, p.currentToken.Line)
	}

	return result, nil
}

func (p *parser) parseSection() (string, error) {
	var (
		sectionName string
		err         error
	)

	if p.currentToken.Type != TOKEN_LBRACKET {
		return "", fmt.Errorf("expected '[' at line %d", p.currentToken.Line)
	}
	if err = p.nextToken(); err != nil {
		return "", err
	}

	sectionName = p.currentToken.Value
	if err = p.nextToken(); err != nil {
		return "", err
	}

	if p.currentToken.Type != TOKEN_RBRACKET {
		return "", fmt.Errorf("expected ']' at line %d", p.currentToken.Line)
	}
	if err = p.nextToken(); err != nil {
		return "", err
	}

	// skip newline token
	if p.currentToken.Type == TOKEN_NEWLINE {
		if err = p.nextToken(); err != nil {
			return "", err
		}
	}

	return sectionName, nil
}

func (p *parser) parseKeyValue() (string, any, error) {
	var (
		key   string
		value any
		err   error
	)

	if p.currentToken.Type != TOKEN_IDENTIFIER {
		return "", nil, fmt.Errorf("expected identifier at line %d", p.currentToken.Line)
	}
	key = p.currentToken.Value
	if err = p.nextToken(); err != nil {
		return "", nil, err
	}

	if p.currentToken.Type != TOKEN_EQUALS {
		return "", nil, fmt.Errorf("expected '=' at line %d", p.currentToken.Line)
	}
	if err = p.nextToken(); err != nil {
		return "", nil, err
	}

	value, err = p.parseValue()
	if err != nil {
		return "", nil, err
	}

	if p.currentToken.Type == TOKEN_NEWLINE {
		if err = p.nextToken(); err != nil {
			return "", nil, err
		}
	}

	return key, value, nil
}

func (p *parser) parseValue() (any, error) {
	switch p.currentToken.Type {
	case TOKEN_NUMBER:
		return p.parseNumber()

	case TOKEN_STRING:
		return p.parseString()

	case TOKEN_LBRACKET:
		return p.parseList()

	default:
		return nil, fmt.Errorf("unexpected token type %v at line %d", p.currentToken.Type, p.currentToken.Line)
	}
}

func (p *parser) parseNumber() (float64, error) {
	var (
		val float64
		err error
	)
	val, err = strconv.ParseFloat(p.currentToken.Value, 64)
	if err != nil {
		return math.Inf(-1), fmt.Errorf("invalid number '%s' at line %d", p.currentToken.Value, p.currentToken.Line)
	}
	if err = p.nextToken(); err != nil {
		return math.Inf(-1), err
	}

	return val, nil
}

func (p *parser) parseString() (string, error) {
	var (
		val string
		err error
	)
	val = p.currentToken.Value
	if err = p.nextToken(); err != nil {
		return "", err
	}

	return val, nil
}

func (p *parser) parseList() (any, error) {
	var (
		val any
		err error
	)

	if p.currentToken.Type != TOKEN_LBRACKET {
		return nil, fmt.Errorf("expected '[' at line %d", p.currentToken.Line)
	}
	if err := p.nextToken(); err != nil {
		return nil, err
	}

	// empty list
	if p.currentToken.Type == TOKEN_RBRACKET {
		if err = p.nextToken(); err != nil {
			return nil, err
		}

		return []any{}, nil
	}

	val, err = p.parseValue()
	if err != nil {
		return nil, err
	}

	switch val.(type) {
	case float64:
		return p.parseNumberList(val.(float64))

	case string:
		return p.parseStringList(val.(string))

	default:
		return nil, fmt.Errorf("unsupported list type at line %d", p.currentToken.Line)
	}

}

func (p *parser) parseNumberList(firstElem float64) ([]float64, error) {
	var (
		result []float64 = make([]float64, 0, 1)
		val    float64
		err    error
	)
	result = append(result, firstElem)

	for p.currentToken.Type == TOKEN_COMMA {
		if err = p.nextToken(); err != nil {
			return nil, err
		}

		if p.currentToken.Type != TOKEN_NUMBER {
			return nil, fmt.Errorf("expected number in list at line %d", p.currentToken.Line)
		}

		val, err = p.parseNumber()
		if err != nil {
			return nil, err
		}

		result = append(result, val)
	}

	if p.currentToken.Type != TOKEN_RBRACKET {
		return nil, fmt.Errorf("expected ']' at line %d", p.currentToken.Line)
	}

	if err = p.nextToken(); err != nil {
		return nil, err
	}

	return result, nil
}

func (p *parser) parseStringList(firstElem string) ([]string, error) {
	var (
		result []string = make([]string, 0, 1)
		val    string
		err    error
	)
	result = append(result, firstElem)

	for p.currentToken.Type == TOKEN_COMMA {
		if err = p.nextToken(); err != nil {
			return nil, err
		}

		if p.currentToken.Type != TOKEN_STRING {
			return nil, fmt.Errorf("expected string in list at line %d", p.currentToken.Line)
		}

		val, err = p.parseString()
		if err != nil {
			return nil, err
		}

		result = append(result, val)
	}

	if p.currentToken.Type != TOKEN_RBRACKET {
		return nil, fmt.Errorf("expected ']' at line %d", p.currentToken.Line)
	}

	if err = p.nextToken(); err != nil {
		return nil, err
	}

	return result, nil
}
