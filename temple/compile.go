package temple

import "strings"

func evaluateTokens(tokens []Token) (string, bool) {
	if len(tokens) == 0 || tokens[0].T == TokenOperator || tokens[len(tokens)-1].T == TokenOperator || len(tokens)%2 == 0 {
		return "", false
	}

	result := ""
	succeeded := false
	previousOperation := "+"

	for i, token := range tokens {
		if i%2 == 0 {
			if token.T == TokenOperator {
				return "", false
			}

			switch previousOperation {
			case "+":
				if token.T == TokenEvaluated {
					succeeded = true
					result += token.Value
				}
			case "|":
				if result == "" && token.T == TokenEvaluated {
					succeeded = true
					result = token.Value
				}
			case "&":
				if succeeded && token.T == TokenEvaluated {
					succeeded = true
					result = token.Value
				} else {
					succeeded = false
				}
			default:
				return "", false
			}
		} else {
			if token.T != TokenOperator {
				return "", false
			}
			previousOperation = token.Value
		}
	}

	return result, succeeded
}

// Compile compiles a string expression
func Compile(tmpl string, lookupVar LookupFunc, lookupEnv LookupFunc) (string, error) {
	if strings.TrimSpace(tmpl) == "" {
		return tmpl, nil
	}

	tokens, err := Lex(tmpl)
	if err != nil {
		return "", err
	}

	evaluatedTokens, err := Emit(tokens, lookupVar, lookupEnv)
	if err != nil {
		return "", err
	}

	if result, succeeded := evaluateTokens(evaluatedTokens); succeeded {
		return result, nil
	} else {
		return tmpl, nil
	}
}
