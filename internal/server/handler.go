package server

import (
	"github.com/mhx1467/httpfromtcp/internal/request"
	"github.com/mhx1467/httpfromtcp/internal/response"
)

type Handler func(w response.Writer, req *request.Request)
