package tommy

// parsedToml is a map within a map
// map[string]map[string]any
// the most external key is the section name
// while the internal key is the variable name
func Parse(input string) (ParsedToml, error) {
	var (
		parser *parser
		err    error
	)
	parser, err = newParser(input)
	if err != nil {
		return nil, err
	}

	return parser.parse()
}
