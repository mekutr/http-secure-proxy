package sqli

import (
	"fmt"

	"github.com/mekutr/http-secure-proxy/internal/app/util"
)

type Reason struct {
	Pattern     string
	Description string
}

type detector func([]*Token) ([]*Reason, error)

// Define preloaded detectors here
var detectors = []detector{
	detectLogicalExpressions,
	detectKeywordSequences,
	detectComments,
	detectStatements,
}

func Detect(input string) ([]*Reason, error) {
	var reasons []*Reason

	normalized, err := util.NormalizeDefault(input)
	if err != nil {
		return nil, err
	}

	tokens := tokenize(normalized)

	for _, d := range detectors {
		detectedReasons, err := d(tokens)
		if err != nil {
			return nil, err
		}
		reasons = append(reasons, detectedReasons...)
	}

	return reasons, nil

}

// detectLogicalExpressions checks for logical expressions such as "OR number=number"
func detectLogicalExpressions(tokens []*Token) ([]*Reason, error) {
	var reasons []*Reason

	for i := 0; i < len(tokens)-3; i++ {
		t1, t2, t3, t4 := tokens[i], tokens[i+1], tokens[i+2], tokens[i+3]

		orOp := t1.Type == TokenWord && (t1.Text == "or" || t1.Text == "and")
		logicExp := t2.Type == TokenNumber && t3.Type == TokenOperator && t4.Type == TokenNumber

		if orOp && logicExp {
			r := &Reason{
				Pattern:     fmt.Sprintf("%s %s%s%s", t1.Text, t2.Text, t3.Text, t4.Text),
				Description: "logical expression pattern",
			}
			reasons = append(reasons, r)
		}
	}

	return reasons, nil
}

// detectKeywordSequences is used to detect sequence like "union select"
func detectKeywordSequences(tokens []*Token) ([]*Reason, error) {
	var reasons []*Reason

	for i := 0; i < len(tokens)-1; i++ {
		t1, t2 := tokens[i], tokens[i+1]

		if t1.Type == TokenWord && t2.Type == TokenWord {
			if t1.Text == "union" && t2.Text == "select" {
				r := &Reason{
					Pattern:     fmt.Sprintf("%s %s", t1.Text, t2.Text),
					Description: "union select pattern",
				}
				reasons = append(reasons, r)
			}
		}
	}

	return reasons, nil
}

// detectComments is used for detecting sql comments
func detectComments(tokens []*Token) ([]*Reason, error) {
	var reasons []*Reason

	for _, t := range tokens {
		if t.Type == TokenComment {
			r := &Reason{
				Pattern:     t.Text,
				Description: "comment pattern",
			}
			reasons = append(reasons, r)
		}
	}

	return reasons, nil
}

// detectComments is used for detecting sql statements
// It checks for a semicolon between words
func detectStatements(tokens []*Token) ([]*Reason, error) {
	var reasons []*Reason

	for i := 0; i < len(tokens)-1; i++ {
		t1, t2 := tokens[i], tokens[i+1]

		if t1.Type == TokenSemicolon && t2.Type == TokenWord {
			r := &Reason{
				Pattern:     fmt.Sprintf("%s %s", t1.Text, t2.Text),
				Description: "sql statement",
			}
			reasons = append(reasons, r)
		}
	}

	return reasons, nil
}
