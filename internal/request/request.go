package request

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

type ParserState int

const (
	initialized ParserState = iota
	done
)

type Request struct {
	state       ParserState
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

const crlf = "\r\n"
const bufferSize = 8

func RequestFromReader(reader io.Reader) (*Request, error) {

	buf := make([]byte, bufferSize, bufferSize)
	readToIndex := 0

	r := &Request{
		state: initialized,
	}

	for r.state != done {

		newBufSize := bufferSize
		for i := 2; readToIndex >= len(buf); i *= i {
			newBufSize = bufferSize * i
		}
		buf = slices.Grow(buf, newBufSize)

		// read into the buffer
		numBytesRead, err := reader.Read(buf[readToIndex:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				r.state = done
				break
			}
			return nil, err
		}
		readToIndex += numBytesRead

		// parse from the buffer
		numBytesParsed, err := r.parse(buf[:readToIndex])
		if err != nil {
			return nil, err
		}

		// ...
		// Delete the parsedBytes from the buffer

	}

	return r, nil
}

func (r *Request) parse(data []byte) (int, error) {

	if r.state == done {
		return 0, fmt.Errorf("error: trying to read data in a done state")
	}
	if r.state != initialized {
		return 0, fmt.Errorf("error: unknown state")
	}

	requestLine, bytesRead, err := parseRequestLine(string(data))
	if err != nil {
		return 0, err
	}
	if bytesRead == 0 {
		return 0, nil
	}
	r.RequestLine = requestLine
	r.state = done

	return bytesRead, nil
}

func parseRequestLine(data string) (RequestLine, int, error) {

	if !strings.Contains(data, crlf) {
		return RequestLine{}, 0, nil
	}

	lines := strings.Split(data, crlf)
	if len(lines) == 0 {
		return RequestLine{}, 0, fmt.Errorf("Unable to split http request lines - no data passed\n")
	}

	rawRequestLine := lines[0]

	requestLineParts := strings.Split(rawRequestLine, " ")
	if len(requestLineParts) != 3 {
		return RequestLine{}, 0, fmt.Errorf("Request line does not have the all 3 needed members\n")
	}
	httpMethod := requestLineParts[0]
	requestTarget := requestLineParts[1]
	httpVersion := requestLineParts[2]

	if !isOnlyCapitalAlpha(httpMethod) {
		return RequestLine{}, 0, fmt.Errorf("Invalid http method ():'%s'\n", httpMethod)
	}
	if _, ok := validHttpMethod[httpMethod]; !ok {
		return RequestLine{}, 0, fmt.Errorf("Invalid http method:'%s'\n", httpMethod)
	}

	httpVersionParts := strings.Split(httpVersion, "/")
	if httpVersionParts[0] != "HTTP" || httpVersionParts[1] != "1.1" {
		return RequestLine{}, 0, fmt.Errorf("HTTP version invalid - accepts only 'HTTP/1.1'\n")
	}

	requestLine := RequestLine{
		Method:        httpMethod,
		RequestTarget: requestTarget,
		HttpVersion:   httpVersionParts[1],
	}

	readBytes := len(rawRequestLine) + 2 // add back for the split off \r\n

	return requestLine, readBytes, nil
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
