package util

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBindPathParams(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/path1/path2///path3//path4", nil)

	bindData, err := Bind(r)

	assert.Nil(t, err)
	assert.Equal(t, 4, len(bindData))
}

func TestBindQueryParams(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/?a=1&b=2", nil)

	bindData, err := Bind(r)

	assert.Nil(t, err)
	assert.Equal(t, 2, len(bindData))
}

func TestBindURLEncodedForm(t *testing.T) {
	form := url.Values{}
	form.Set("a", "1")
	form.Set("b", "2")
	form.Set("c", "3")
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	bindData, err := Bind(r)

	assert.Nil(t, err)
	assert.Equal(t, 3, len(bindData))
}

func TestBindMultiPartForm(t *testing.T) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	writer.WriteField("a", "1")
	writer.WriteField("b", "2")
	writer.Close()

	r := httptest.NewRequest(http.MethodPost, "/", body)
	r.Header.Set("Content-Type", writer.FormDataContentType())

	bindData, err := Bind(r)
	assert.Nil(t, err)
	assert.Equal(t, 2, len(bindData))
}

func TestBindJSON(t *testing.T) {
	testData := struct {
		Username string `json:"name"`
		Password string `json:"password"`
	}{
		Username: "UsernameTest",
		Password: "PasswordTest ",
	}

	jsonBody, _ := json.Marshal(testData)

	r := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(jsonBody))
	r.Header.Set("Content-Type", "application/json")

	bindData, err := Bind(r)
	assert.Nil(t, err)
	assert.Equal(t, 2, len(bindData))
}
