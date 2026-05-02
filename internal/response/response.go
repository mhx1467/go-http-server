package response

import (
	"fmt"
	"io"
	"strconv"

	"github.com/mhx1467/httpfromtcp/internal/headers"
	"github.com/mhx1467/httpfromtcp/internal/shared"
)

type StatusCode int

const (
	StatusOK                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusInternalServerError StatusCode = 500
)

var StatusCodeToMessageMap = map[StatusCode]string{
	StatusOK:                  "OK",
	StatusBadRequest:          "Bad Request",
	StatusInternalServerError: "Internal Server Error",
}

type WriterState int

const (
	WriterStateStatusLine WriterState = iota
	WriterStateHeaders
	WriterStateBody
	WriterStateDone
)

type Writer struct {
	state          WriterState
	internalWriter io.Writer
}

func NewWriter(w io.Writer) Writer {
	return Writer{
		state:          WriterStateStatusLine,
		internalWriter: w,
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.state != WriterStateStatusLine {
		return fmt.Errorf("Tried to write status line in invalid writer state")
	}

	statusCodeMessage, ok := StatusCodeToMessageMap[statusCode]
	if !ok {
		statusCodeMessage = ""
	}

	statusLine := fmt.Sprintf("HTTP/1.1 %d%s%s", statusCode, " "+statusCodeMessage, shared.CRLF)
	_, err := w.internalWriter.Write([]byte(statusLine))
	if err != nil {
		return err
	}

	w.state = WriterStateHeaders

	return nil
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.state != WriterStateHeaders {
		return fmt.Errorf("Tried to write headers in invalid writer state")
	}

	for headerName, headerValue := range headers {
		// white space before actual value is allowed by RFC 9110
		fieldLine := fmt.Sprintf("%s: %s%s", headerName, headerValue, shared.CRLF)
		_, err := w.internalWriter.Write([]byte(fieldLine))
		if err != nil {
			return err
		}
	}

	// additional CRLF to mark end of headers section
	_, err := w.internalWriter.Write([]byte(shared.CRLF))
	if err != nil {
		return err
	}

	w.state = WriterStateBody

	return nil

}

func (w *Writer) WriteBody(body []byte) (int, error) {
	if w.state != WriterStateBody {
		return 0, fmt.Errorf("Tried to write body in invalid writer state")
	}

	n, err := w.internalWriter.Write(body)
	if err != nil {
		return 0, err
	}

	w.state = WriterStateDone

	return n, nil
}

func (w *Writer) WriteChunkedBody(body []byte) (int, error) {
	if w.state != WriterStateBody {
		return 0, fmt.Errorf("Tried to write body in invalid writer state")
	}

	dataSizeHex := strconv.FormatInt(int64(len(body)), 16)

	chunkParts := [][]byte{
		[]byte(dataSizeHex),
		[]byte(shared.CRLF),
		body,
		[]byte(shared.CRLF),
	}

	for _, chunk := range chunkParts {
		if _, err := w.internalWriter.Write(chunk); err != nil {
			return 0, err
		}
	}

	return 0, nil
}

func (w *Writer) WriteChunkedBodyDone(body []byte) (int, error) {
	if w.state != WriterStateBody {
		return 0, fmt.Errorf("Tried to write body in invalid writer state")
	}
	n, err := w.internalWriter.Write([]byte("0\r\n\r\n"))
	if err != nil {
		return 0, err
	}

	w.state = WriterStateDone

	return n, nil
}

func GetDefaultHeaders(contentLen int) headers.Headers {
	headers := headers.NewHeaders()
	headers.Set("Content-Length", fmt.Sprint(contentLen))
	headers.Set("Connection", "close")
	headers.Set("Content-Type", "text/plain")

	return headers
}
