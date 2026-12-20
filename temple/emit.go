package temple

import (
	"fmt"
	"strconv"
)

func evaluateToken(token *Token, lookupVar func(string) (string, bool), lookupEnv func(string) (string, bool)) error {
	if token == nil {
		return fmt.Errorf("template.evaluateToken nil token pointer was given")
	}

	if lookupEnv == nil {
		return fmt.Errorf("template.evaluateToken nil lookupEnv pointer was given")
	}

	switch token.T {
	case TokenUnknown:
		return fmt.Errorf("template.evaluateToken unknown token: `%s`.", token.Value)
	case TokenOperator:
		return nil
	case TokenNumber:
		token.T = TokenError
		return nil
	case TokenString:
		val, err := strconv.Unquote(token.Value)
		if err != nil {
			token.T = TokenError
		} else {
			token.Value = val
			token.T = TokenEvaluated
		}
		return nil
	case TokenVariable:
		if val, ok := lookupVar(token.Value); ok {
			token.Value = val
			token.T = TokenEvaluated
			return nil
		}
		token.T = TokenError
		return nil
	case TokenEnv:
		if val, ok := lookupEnv(token.Value[1:]); ok {
			token.Value = val
			token.T = TokenEvaluated
			return nil
		}
		token.T = TokenError
		return nil
	default:
		return nil
	}
}

// evaluates all tokens
func Emit(tokens []Token, lookupVar func(string) (string, bool), lookupEnv func(string) (string, bool)) ([]Token, error) {
	if lookupEnv == nil {
		return nil, fmt.Errorf("template.Emit nil lookupEnv pointer was given")
	}

	if lookupVar == nil {
		return nil, fmt.Errorf("template.Emit nil lookupVar pointer was given")
	}

	for i, token := range tokens {
		if err := evaluateToken(&token, lookupVar, lookupEnv); err != nil {
			return nil, err
		}
		tokens[i] = token
	}

	return tokens, nil
}
