package temple

type LookupFunc func(string) (string, bool)

type Temple struct {
	Start   int
	End     int
	Content string
}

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


