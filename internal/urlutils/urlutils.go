package urlutils

import (
	"fmt"
	"net/url"
	"path"
	"strings"
)

// parses and normalizes the input URL.
// hein?? kya?? ye kya bak rahe ho ...
func ParseURL(rawURL string) (*url.URL, string, error) {
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}

	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return nil, "", fmt.Errorf("invalid URL: %w", err)
	}

	return u, rawURL, nil
}

// guesses the output file name from the URL path.
// pata lagao daya, kon hai ye
func InferFileName(u *url.URL) string {
	name := path.Base(u.Path)
	if name == "." || name == "/" || name == "" {
		return "index.html"
	}
	return name
}
