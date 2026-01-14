package request

import (
	"net"
	"net/http"
)

func GetRemoteHost(r *http.Request) (string, error) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "", err
	}
	return host, nil
}

func GetAuthToken(r *http.Request) string {
	authToken := r.Header.Get("Authorization")
	if authToken == "" {
		return authToken
	}

	cookie, _ := r.Cookie("Authorization")
	return cookie.Value
}
