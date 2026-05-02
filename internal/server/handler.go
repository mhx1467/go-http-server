package server

import (
	"io"

	"github.com/mhx1467/httpfromtcp/internal/request"
	"github.com/mhx1467/httpfromtcp/internal/response"
)

type HandlerError struct {
	StatusCode    response.StatusCode
	StatusMessage string
}

func (he *HandlerError) Write(w io.Writer) error {
	err := response.WriteStatusLine(w, he.StatusCode)
	if err != nil {
		return err
	}

	err = response.WriteHeaders(w, response.GetDefaultHeaders(len(he.StatusMessage)))
	if err != nil {
		return err
	}

	response.WriteBody(w, []byte(he.StatusMessage))

	return nil
}

type Handler func(w io.Writer, req *request.Request) *HandlerError
