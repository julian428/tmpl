package temple

import (
	"strings"
	"unicode"
)

type TokenType int

const (
	TokenUnknown TokenType = iota
	TokenOperator
	TokenNumber
	TokenString
	TokenVariable
	TokenEnv

	TokenEvaluated
	TokenError
)

type Token struct {
	Value string
	T     TokenType
}

// split a string into parts that are in quotes and out of quotes
func splitQuotes(s string) []string {
	var result []string
	start := 0
	inQuote := false

	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && inQuote {
			i++
		} else if s[i] == '"' {
			if !inQuote {
				if i > start {
					result = append(result, s[start:i])
				}
				start = i
				inQuote = true
			} else {
				result = append(result, s[start:i+1])
				start = i + 1
				inQuote = false
			}
		}
	}

	if start < len(s) {
		result = append(result, s[start:])
	}
	return result
}

// determines in what token type the char should be
func charTokenType(c rune, currentType TokenType, env bool) (TokenType, bool) {
	if c == '$' {
		return TokenEnv, true
	} else if unicode.IsLetter(c) || c == '_' {
		if env {
			return TokenEnv, true
		}
		return TokenVariable, false
	} else if unicode.IsDigit(c) {
		if currentType == TokenVariable || currentType == TokenEnv {
			return currentType, currentType == TokenEnv
		}
		return TokenNumber, false
	} else {
		return TokenOperator, false
	}
}

// scan a string, divide it into tokens and categorize them
func scanString(s string) ([]Token, error) {
	if strings.HasPrefix(s, "\"") {
		return []Token{Token{Value: s, T: TokenString}}, nil
	}

	var tokens []Token
	currentType := TokenUnknown
	env := false

	lastSplit := 0
	for i, c := range s {
		nextType, newEnv := charTokenType(c, currentType, env)
		env = newEnv
		if i != 0 && nextType != currentType {
			tokens = append(tokens, Token{
				Value: s[lastSplit:i],
				T:     currentType,
			})
			lastSplit = i
		}
		currentType = nextType
	}

	tokens = append(tokens, Token{
		Value: s[lastSplit:],
		T:     currentType,
	})

	return tokens, nil
}

// convert a temple expression into tokens
func Lex(tmpl string) ([]Token, error) {
	var sliced []string
	for _, slice := range splitQuotes(tmpl) {
		if strings.HasPrefix(slice, "\"") {
			sliced = append(sliced, slice)
			continue
		}

		split := strings.Fields(slice)
		sliced = append(sliced, split...)
	}

	var tokens []Token
	for _, slice := range sliced {
		tokenized, err := scanString(slice)
		if err != nil {
			return []Token{}, err
		}

		tokens = append(tokens, tokenized...)
	}

	return tokens, nil
}
