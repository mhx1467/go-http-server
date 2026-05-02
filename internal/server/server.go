package server

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"

	"github.com/mhx1467/httpfromtcp/internal/request"
	"github.com/mhx1467/httpfromtcp/internal/response"
)

type Server struct {
	Port        int
	Listener    net.Listener
	IsClosed    atomic.Bool
	HandlerFunc Handler
}

func Serve(port int, handler Handler) (*Server, error) {
	server := &Server{
		Port:        port,
		IsClosed:    atomic.Bool{},
		HandlerFunc: handler,
	}

	listener, err := net.Listen("tcp4", fmt.Sprintf("localhost:%d", server.Port))
	if err != nil {
		return nil, err
	}

	server.Listener = listener
	go server.listen()

	server.IsClosed.Store(false)

	return server, nil
}

func (s *Server) Close() error {
	if s.Listener == nil {
		return fmt.Errorf("Server has no active listener")
	}

	err := s.Listener.Close()
	if err != nil {
		return err
	}

	s.IsClosed.Store(true)

	return nil
}

func (s *Server) handle(conn net.Conn) error {
	defer conn.Close()

	w := response.NewWriter(conn)
	defer w.Finalize()

	r, err := request.RequestFromReader(conn)
	if err != nil {
		errorMessage := err.Error()

		if writeErr := w.WriteStatusLine(response.StatusInternalServerError); writeErr != nil {
			return writeErr
		}

		if writeErr := w.WriteHeaders(response.GetDefaultHeaders(len(errorMessage))); writeErr != nil {
			return writeErr
		}

		if _, writeErr := w.WriteBody([]byte(errorMessage)); writeErr != nil {
			return writeErr
		}

		return nil
	}

	s.HandlerFunc(w, r)

	return nil
}

func (s *Server) listen() {
	for {
		if s.IsClosed.Load() == true {
			log.Fatal("Tried handling request via already closed connection")
		}

		conn, err := s.Listener.Accept()
		if err != nil {
			log.Fatal(err)
		}

		err = s.handle(conn)
		if err != nil {
			log.Printf("Failed to handle incoming request: %v\n", err)
		}

	}
}
