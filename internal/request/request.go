package request

import (
	"fmt"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\r\n")
	if len(lines) == 0 {
		return nil, fmt.Errorf("Unable to split http request lines - no data passed\n")
	}
	rawRequestLine := lines[0]
	requestLine, err := parseRequestLine(rawRequestLine)
	if err != nil {
		return nil, err
	}

	r := Request{
		RequestLine: requestLine,
	}

	return &r, nil
}

func parseRequestLine(raw string) (RequestLine, error) {
	requestLineParts := strings.Split(raw, " ")
	if len(requestLineParts) != 3 {
		return RequestLine{}, fmt.Errorf("Request line does not have the all 3 needed members\n")
	}
	httpMethod := requestLineParts[0]
	requestTarget := requestLineParts[1]
	httpVersion := requestLineParts[2]

	if !isOnlyCapitalAlpha(httpMethod) {
		return RequestLine{}, fmt.Errorf("Invalid http method ():'%s'\n", httpMethod)
	}
	if _, ok := validHttpMethod[httpMethod]; !ok {
		return RequestLine{}, fmt.Errorf("Invalid http method:'%s'\n", httpMethod)
	}

	httpVersionParts := strings.Split(httpVersion, "/")
	if httpVersionParts[0] != "HTTP" || httpVersionParts[1] != "1.1" {
		return RequestLine{}, fmt.Errorf("HTTP version invalid - accepts only 'HTTP/1.1'\n")
	}

	requestLine := RequestLine{
		Method:        httpMethod,
		RequestTarget: requestTarget,
		HttpVersion:   httpVersionParts[1],
	}

	return requestLine, nil
}

// only ASII characters
func isOnlyCapitalAlpha(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 'A' || s[i] > 'Z' {
			return false
		}
	}

	return true
}

var validHttpMethod = map[string]bool{
	"GET":     true,
	"HEAD":    true,
	"POST":    true,
	"PUT":     true,
	"DELETE":  true,
	"CONNECT": true,
	"OPTIONS": true,
	"TRACE":   true,
}
