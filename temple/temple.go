package temple

// LookupFunc is the function type that has a string argument and returns the found value and a bool that determines if it was found or not
type LookupFunc func(string) (string, bool)

// Temple holds a {{...}} expression. Its start end end including the parenthesis. Its content between {{ }}
type Temple struct {
	Start   int
	End     int
	Content string
}

// TokenType is the token type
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

// Token holds the value of a token and it's type (TokenType)
type Token struct {
	Value string
	T     TokenType
}
