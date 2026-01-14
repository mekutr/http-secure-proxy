package sqli

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDetectLogicalExpressions(t *testing.T) {
	input := "user ' OR 111=111"

	actual, err := Detect(input)
	expected := []*Reason{
		{
			Pattern:     "or 111=111",
			Description: "logical expression pattern",
		},
	}

	assert.Nil(t, err)
	assert.Equal(t, expected, actual)
}

func TestDetectKeywordSequences(t *testing.T) {
	input := "user UNION SELECT * FROM Users"

	actual, err := Detect(input)
	expected := []*Reason{
		{
			Pattern:     "union select",
			Description: "union select pattern",
		},
	}

	assert.Nil(t, err)
	assert.Equal(t, expected, actual)
}

func TestDetectComments(t *testing.T) {
	input := "user ' OR 111=111 --"

	actual, err := Detect(input)
	expected := []*Reason{
		{
			Pattern:     "or 111=111",
			Description: "logical expression pattern",
		},
		{
			Pattern:     "--",
			Description: "comment pattern",
		},
	}

	assert.Nil(t, err)
	assert.Equal(t, expected, actual)
}

func TestDetectStatements(t *testing.T) {
	input := "' ; INSERT INTO Users (Username, Password) VALUES ('test', 'pass'); "

	actual, err := Detect(input)
	expected := []*Reason{
		{
			Pattern:     "; insert",
			Description: "sql statement",
		},
	}

	assert.Nil(t, err)
	assert.Equal(t, expected, actual)
}
