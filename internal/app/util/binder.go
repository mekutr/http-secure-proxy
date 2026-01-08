package util

import (
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
)

type BindData = map[string]string

func Bind(r *http.Request) (BindData, error) {
	bindData := BindData{}
	bindQueryParams(r, bindData)

	ct := r.Header.Get("Content-Type")
	mediaType, _, _ := mime.ParseMediaType(ct)

	body, err := readRequestBody(r)
	if err != nil {
		return nil, err
	}

	if mediaType == "application/x-www-form-urlencoded" {
		err = bindURLEncodedForm(r, bindData)
		if err != nil {
			return nil, err
		}
		restoreRequestBody(r, body)
	} else if mediaType == "multipart/form-data" {
		err = bindMultiPartForm(r, bindData)
		if err != nil {
			return nil, err
		}
		restoreRequestBody(r, body)
	} else if mediaType == "application/json" {
		err = bindJSON(body, bindData)
		if err != nil {
			return nil, err
		}
	}

	return bindData, nil
}

func bindQueryParams(r *http.Request, bindData BindData) {
	prefix := "qp_"
	vals := r.URL.Query()
	for k, v := range vals {
		bindData[prefix+k] = v[0]
	}
}

func bindURLEncodedForm(r *http.Request, bindData BindData) error {
	prefix := "f_"
	err := r.ParseForm()
	if err != nil {
		return err
	}
	for k, v := range r.PostForm {
		bindData[prefix+k] = v[0]
	}
	return nil
}

func bindMultiPartForm(r *http.Request, bindData BindData) error {
	prefix := "mpf_"
	err := r.ParseMultipartForm(10 << 20) // 10MB
	if err != nil {
		return err
	}
	for k, v := range r.MultipartForm.Value {
		bindData[prefix+k] = v[0]
	}
	return nil
}

func bindJSON(body []byte, bindData BindData) error {
	var data any
	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}
	extractJSONValues("", data, bindData)
	return nil
}

func extractJSONValues(path string, value any, bindData BindData) {
	prefix := "json_"
	switch t := value.(type) {
	case map[string]any:
		for k, v := range t {
			extractJSONValues(path+"."+k, v, bindData)
		}
	case []any:
		for i, v := range t {
			extractJSONValues(fmt.Sprintf("%s[%d]", path, i), v, bindData)
		}
	case string:
		bindData[prefix+path] = value.(string)
	}
}
