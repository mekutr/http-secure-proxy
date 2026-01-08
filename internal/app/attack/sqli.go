package attack

type SQLiTokenType int

const (
	TokenWord SQLiTokenType = iota
	TokenNumber
	TokenQuote
	TokenOperator
	TokenComment
	TokenParentheses
	TokenSemicolon
)

type Token struct {
	Type SQLiTokenType
	Text string
}
