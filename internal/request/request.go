package request

import (
	"fmt"
	"io"
	"strings"
	"unicode"
)

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type Request struct {
	RequestLine RequestLine
}

const CLRF = "\r\n"

func parseRequestLine(requestLine string) (*RequestLine, error) {
	requestLineParts := strings.Split(requestLine, " ")
	invalidRequestLineFormatError := fmt.Errorf("Invalid request line format")

	if len(requestLineParts) != 3 {
		return &RequestLine{}, invalidRequestLineFormatError
	}

	// check if method only contains upper-case letters
	method := requestLineParts[0]
	for _, letter := range method {
		if isUpperLetter := unicode.IsUpper(letter); !isUpperLetter {
			return &RequestLine{}, invalidRequestLineFormatError
		}
	}

	extractedVersion := strings.Split(requestLineParts[2], "/")[1]
	// only support HTTP/1.1
	if extractedVersion != "1.1" {
		return &RequestLine{}, invalidRequestLineFormatError
	}

	parsedRequestLine := RequestLine{
		HttpVersion:   extractedVersion,
		RequestTarget: requestLineParts[1],
		Method:        method,
	}

	return &parsedRequestLine, nil
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	content, err := io.ReadAll(reader)
	if err != nil {
		return &Request{}, err
	}

	lines := strings.Split(string(content), CLRF)
	if len(lines) == 0 {
		return &Request{}, fmt.Errorf("Empty request received")
	}

	requestLineStr := lines[0]
	requestLine, err := parseRequestLine(requestLineStr)
	if err != nil {
		return &Request{}, err
	}

	request := Request{
		RequestLine: *requestLine,
	}

	return &request, nil
}
