package fileinclusion

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDetectTraversalPath_UnixPath(t *testing.T) {
	input := "../../etc/apache2/apache2.conf"

	actual, err := Detect(input)
	expected := []string{
		"traversal path",
		"forbidden path",
	}

	assert.Nil(t, err)
	assert.Equal(t, expected, actual)
}

func TestDetectForbiddenPath(t *testing.T) {
	input := "C:\\\\windows"

	actual, err := Detect(input)
	expected := []string{
		"forbidden path",
	}

	assert.Nil(t, err)
	assert.Equal(t, expected, actual)
}

func TestDetectRfiURLSchema(t *testing.T) {
	input := "https://victim.com/index.php?page=about.php"

	actual, err := Detect(input)
	expected := []string{
		"RFI URL schema",
	}

	assert.Nil(t, err)
	assert.Equal(t, expected, actual)
}
