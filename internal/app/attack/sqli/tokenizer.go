package sqli

import (
	"strings"
	"unicode"
)

type TokenType int

const (
	TokenWord TokenType = iota
	TokenNumber
	TokenQuote
	TokenOperator
	TokenComment
	TokenParentheses
	TokenSemicolon
)

type Token struct {
	Type TokenType
	Text string
}

func tokenize(input string) []*Token {
	var tokens []*Token
	runes := []rune(input)

	for i := 0; i < len(runes); {
		r := runes[i]

		// quotes
		if r == '\'' || r == '"' {
			tokens = append(tokens, &Token{TokenQuote, string(r)})
			i++
			continue
		}

		// comments
		if r == '-' && i+1 < len(runes) && runes[i+1] == '-' {
			tokens = append(tokens, &Token{TokenComment, "--"})
			i += 2
			continue
		}
		if r == '/' && i+1 < len(runes) && runes[i+1] == '*' {
			tokens = append(tokens, &Token{TokenComment, "/*"})
			i += 2
			continue
		}

		// operators
		if strings.ContainsRune("=!<>", r) {
			tokens = append(tokens, &Token{TokenOperator, string(runes[i])})
			i++
			continue
		}

		// semicolon
		if r == ';' {
			tokens = append(tokens, &Token{TokenSemicolon, ";"})
			i++
			continue
		}

		// parentheses
		if r == '(' || r == ')' {
			tokens = append(tokens, &Token{TokenParentheses, string(r)})
			i++
			continue
		}

		// numbers
		if unicode.IsDigit(r) {
			s := i
			for i < len(runes) && unicode.IsDigit(runes[i]) {
				i++
			}
			tokens = append(tokens, &Token{TokenNumber, string(runes[s:i])})
			continue
		}

		// words
		if unicode.IsLetter(r) {
			s := i
			for i < len(runes) && unicode.IsLetter(runes[i]) {
				i++
			}
			tokens = append(tokens, &Token{TokenWord, string(runes[s:i])})
			continue
		}

		i++
	}

	return tokens
}
