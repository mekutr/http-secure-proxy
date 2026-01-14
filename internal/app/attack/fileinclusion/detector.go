package fileinclusion

import (
	"path"
	"strings"

	"github.com/mekutr/http-secure-proxy/internal/app/util"
)

// dangerous traversal paths
var traversalPaths = []string{
	"../",
	"/..",
	"..%", // Detects URL-encoded traversal, ex: ..%2f..%2fetc%2fpasswd
}

// Preloaded well known forbidden path list
var forbiddenPaths = []string{
	"/etc",
	"/proc",
	"/var",
	"/root",
	"/home",
	"/boot",
	"/sys",
	"c:/windows",
	"c:/users",
	"c:/program files",
	"win.ini",
	"system32",
}

// Remote file inclusion URL schemas.
// normalizePath call removes multiple path separators.
var rfiURLSchemas = []string{
	"http:/",
	"https:/",
	"ftp:/",
	"ftps:/",
}

func Detect(input string) ([]string, error) {
	normalized, err := util.NormalizeDefault(input)
	if err != nil {
		return nil, err
	}
	normalizedPath := normalizePath(normalized)

	var reasons []string

	if detectTraversalPath(normalizedPath) {
		reasons = append(reasons, "traversal path")
	}

	if detectForbiddenPath(normalizedPath) {
		reasons = append(reasons, "forbidden path")
	}

	if detectRfiURLSchema(normalizedPath) {
		reasons = append(reasons, "RFI URL schema")
	}

	return reasons, nil
}

// normalizePath turns a windows path to a unix path and calls path.Clean
func normalizePath(s string) string {
	s = strings.ReplaceAll(s, "\\", "/")
	s = path.Clean(s)
	return s
}

func detectForbiddenPath(input string) bool {
	return contains(input, forbiddenPaths)
}

func detectTraversalPath(input string) bool {
	return contains(input, traversalPaths)
}

func detectRfiURLSchema(input string) bool {
	return contains(input, rfiURLSchemas)
}

func contains(s string, substrList []string) bool {
	for _, substr := range substrList {
		if strings.Contains(s, substr) {
			return true
		}
	}
	return false
}
