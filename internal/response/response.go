package response

import (
	"fmt"
	"io"

	"github.com/mhx1467/httpfromtcp/internal/headers"
	"github.com/mhx1467/httpfromtcp/internal/shared"
)

type StatusCode int

const (
	StatusOK                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusInternalServerError StatusCode = 500
)

var statusCodeToMessageMap = map[StatusCode]string{
	StatusOK:                  "OK",
	StatusBadRequest:          "Bad Request",
	StatusInternalServerError: "Internal Server Error",
}

func WriteStatusLine(w io.Writer, statusCode StatusCode) error {
	statusCodeMessage, ok := statusCodeToMessageMap[statusCode]
	if !ok {
		statusCodeMessage = ""
	}

	statusLine := fmt.Sprintf("HTTP/1.1 %d%s%s", statusCode, " "+statusCodeMessage, shared.CRLF)
	_, err := w.Write([]byte(statusLine))
	if err != nil {
		return err
	}

	return nil
}

func WriteBody(w io.Writer, body []byte) (int, error) {
	return w.Write(body)
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	headers := headers.NewHeaders()
	headers.Set("Content-Length", fmt.Sprint(contentLen))
	headers.Set("Connection", "close")
	headers.Set("Content-Type", "text/plain")

	return headers
}

func WriteHeaders(w io.Writer, headers headers.Headers) error {
	for headerName, headerValue := range headers {
		// white space before actual value is allowed by RFC 9110
		fieldLine := fmt.Sprintf("%s: %s%s", headerName, headerValue, shared.CRLF)
		_, err := w.Write([]byte(fieldLine))
		if err != nil {
			return err
		}
	}

	// additional CRLF to mark end of headers section
	_, err := w.Write([]byte(shared.CRLF))
	if err != nil {
		return err
	}

	return nil

}
