package util

import (
	"net/url"
	"strings"
	"unicode"
)

const defaultRecursiveDecodeCount = 3

func NormalizeDefault(input string) (string, error) {
	return Normalize(input, defaultRecursiveDecodeCount)
}

func Normalize(input string, recursiveDecodeCount int) (string, error) {
	decoded, err := recursiveURLDecode(input, recursiveDecodeCount)
	if err != nil {
		return "", err
	}

	decoded = strings.ToLower(decoded)

	decoded = normalizeWhiteSpace(decoded)

	return decoded, nil
}

// recursiveURLDecode recursively decodes input until it reaches the limit defined by count
// If the previously decoded value is the same as the current unescaped value, we can early return
// If any error occurs, it returns an empty string
func recursiveURLDecode(input string, count int) (string, error) {
	decoded := input
	for i := 0; i < count; i++ {
		unescaped, err := url.QueryUnescape(decoded)
		if err != nil {
			return "", err
		}
		if unescaped != decoded {
			decoded = unescaped
		} else {
			return decoded, nil
		}
	}
	return decoded, nil
}

// normalizeWhiteSpace replaces all whitespaces with ' ' and removes extra white spaces
func normalizeWhiteSpace(input string) string {
	var builder strings.Builder

	prevSpace := false
	for _, c := range input {
		if unicode.IsSpace(c) {
			if !prevSpace {
				builder.WriteByte(' ')
				prevSpace = true
			}
		} else {
			builder.WriteRune(c)
			prevSpace = false
		}
	}

	return strings.TrimSpace(builder.String())
}
