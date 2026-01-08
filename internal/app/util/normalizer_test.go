package util

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDefaultNormalize(t *testing.T) {
	testStr := "HeRe is the tEst string fOr NorMalize"
	escaped := escape(testStr, defaultRecursiveDecodeCount)
	normalized, err := NormalizeDefault(escaped)

	expected := "here is the test string for normalize"
	assert.Nil(t, err)
	assert.Equal(t, expected, normalized)
}

func TestDefaultNormalize_withExtraWhiteSpace(t *testing.T) {
	testStr := "Here is 	  the TEST STRING   	for normalize"
	escaped := escape(testStr, defaultRecursiveDecodeCount)
	normalized, err := NormalizeDefault(escaped)

	expected := "here is the test string for normalize"
	assert.Nil(t, err)
	assert.Equal(t, expected, normalized)
}

func escape(input string, count int) string {
	retVal := input
	for i := 0; i < count; i++ {
		retVal = url.QueryEscape(retVal)
	}
	return retVal
}
