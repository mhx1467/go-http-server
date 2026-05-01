package request

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"

	"github.com/mhx1467/httpfromtcp/internal/headers"
	"github.com/mhx1467/httpfromtcp/internal/shared"
)

const BUFF_SIZE = 8

type RequestParserState int

const (
	StateInit RequestParserState = iota
	StateParsingHeaders
	StateParsingBody
	StateDone
)

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
	ParserState RequestParserState
}

func (r *Request) singleParse(data []byte) (int, error) {
	switch r.ParserState {
	case StateInit:
		requestLine, n, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}

		if n == 0 {
			return 0, nil
		}

		// right now we only care about request-line; therefore we are done after successfully parsing first line of the message
		r.RequestLine = *requestLine
		r.ParserState = StateParsingHeaders

		return n, nil
	case StateParsingHeaders:
		headers := headers.NewHeaders()
		n, done, err := headers.Parse(data)

		if err != nil {
			return 0, err
		}

		if n == 0 {
			return 0, nil
		}

		if r.Headers != nil {
			for fieldName, fieldValue := range headers {
				r.Headers[fieldName] = fieldValue
			}
		} else {
			r.Headers = headers
		}

		if !done {
			return 0, nil
		}

		r.ParserState = StateParsingBody

		return n, nil
	case StateParsingBody:
		contentLength, err := r.Headers.Get("Content-Length")
		if err != nil || contentLength == "0" || contentLength == "" || len(data) == 0 {
			r.ParserState = StateDone
			return 0, nil
		}

		r.Body = data
		contentLengthInt, err := strconv.Atoi(contentLength)
		if err != nil {
			return 0, err
		}

		if len(r.Body) < contentLengthInt {
			return 0, nil
		} else if len(r.Body) > contentLengthInt {
			return 0, fmt.Errorf("Total body size is greater than provided Content-Length value")
		}
		r.ParserState = StateDone
		return len(data), nil

	case StateDone:
		return 0, fmt.Errorf("trying to read data with parser in done state")
	}

	return 0, fmt.Errorf("unknown parser state encountered")
}

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for r.ParserState != StateDone {
		n, err := r.singleParse(data[totalBytesParsed:])

		if err != nil {
			return 0, err
		}

		if n == 0 {
			return totalBytesParsed, nil
		}

		totalBytesParsed += n
	}

	return totalBytesParsed, nil
}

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

func parseRequestLine(data []byte) (requestLine *RequestLine, n int, err error) {
	idx := bytes.Index(data, []byte(shared.CRLF))
	if idx == -1 {
		// assuming data is a stream, we are not returning error here, as we can possibly get CRLF in next batch
		return nil, 0, nil
	}

	// idx holds position of first CRLF representing end of first line in valid request-line
	requestLineText := string(data[:idx])
	requestLine, err = requestLineFromString(requestLineText)
	if err != nil {
		return nil, 0, err
	}
	bytesRead := len(data[:idx]) + len(shared.CRLF)

	return requestLine, bytesRead, nil
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := &Request{
		RequestLine: RequestLine{},
		ParserState: StateInit,
	}

	buff := make([]byte, BUFF_SIZE)
	// first spot where we can put data in buffer; how much data we read in given iteration; how much data we parsed in given iteration
	indexToRead, bytesRead, bytesParsed := 0, 0, 0
	var err error

	for {
		// check if we have enough space in buffer for another raw data read; if not double it in size, and copy all existing data
		if indexToRead == len(buff) {
			newBuff := make([]byte, len(buff)*2)
			copy(newBuff, buff)
			buff = newBuff
		}

		// read raw data to buffer starting from indexToRead; in case of incomplete stream, parser will not update request state, and we will grow data in buffer
		bytesRead, err = reader.Read(buff[indexToRead:])
		readError := err
		if readError != nil && readError != io.EOF {
			return nil, err
		}
		indexToRead += bytesRead

		bytesParsed, err = request.parse(buff[:indexToRead])
		if err != nil {
			return nil, err
		}

		if bytesParsed > 0 {
			copy(buff, buff[bytesParsed:indexToRead])
			indexToRead -= bytesParsed
		}

		if request.ParserState == StateDone {
			break
		}

		if readError == io.EOF {
			if request.ParserState != StateDone {
				return nil, fmt.Errorf("incomplete request: EOF before request was fully parsed")
			}
			break
		}
	}

	return request, nil
}
