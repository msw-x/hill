package xhttp

import (
	"net/http"
	"net/url"
)

func NormalizeURL(s string) string {
	hasScheme := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ':' {
			// Make sure that there is at least one character before the ':'
			if i > 0 {
				hasScheme = true
			}
			break
		}
		// If you see a '/', it means there is no scheme
		if c == '/' {
			break
		}
	}
	if !hasScheme {
		s = "https://" + s
	}
	return s
}

func ProxyURL(s string) func(*http.Request) (*url.URL, error) {
	v, err := url.Parse(s)
	return func(*http.Request) (*url.URL, error) {
		return v, err
	}
}
