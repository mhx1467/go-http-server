package request

import (
	"bytes"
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

func requestLineFromString(str string) (*RequestLine, error) {
	requestLineParts := strings.Split(str, " ")
	invalidRequestLineFormatError := fmt.Errorf("Invalid request-line format")

	if len(requestLineParts) != 3 {
		return nil, invalidRequestLineFormatError
	}

	// check if method only contains upper-case letters
	method := requestLineParts[0]
	for _, letter := range method {
		if isUpperLetter := unicode.IsUpper(letter); !isUpperLetter {
			return nil, invalidRequestLineFormatError
		}
	}

	extractedVersion := strings.Split(requestLineParts[2], "/")[1]
	// only support HTTP/1.1
	if extractedVersion != "1.1" {
		return nil, invalidRequestLineFormatError
	}

	parsedRequestLine := RequestLine{
		HttpVersion:   extractedVersion,
		RequestTarget: requestLineParts[1],
		Method:        method,
	}

	return &parsedRequestLine, nil
}

func parseRequestLine(data []byte) (*RequestLine, error) {
	idx := bytes.Index(data, []byte(CLRF))
	if idx == -1 {
		return nil, fmt.Errorf("Could not find CRLF in request-line")
	}

	// idx holds position of first CRLF representing end of first line in valid request-line
	requestLineText := string(data[:idx])
	requestLine, err := requestLineFromString(requestLineText)
	if err != nil {
		return nil, err
	}

	return requestLine, nil
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	content, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	requestLine, err := parseRequestLine(content)
	if err != nil {
		return nil, err
	}

	request := Request{
		RequestLine: *requestLine,
	}

	return &request, nil
}
