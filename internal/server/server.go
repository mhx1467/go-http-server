package server

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"

	"github.com/mhx1467/httpfromtcp/internal/response"
)

type Server struct {
	Port     int
	Listener net.Listener
	IsClosed atomic.Bool
}

func Serve(port int) (*Server, error) {
	server := &Server{
		Port:     port,
		IsClosed: atomic.Bool{},
	}

	listener, err := net.Listen("tcp4", fmt.Sprintf("localhost:%d", server.Port))
	if err != nil {
		return nil, err
	}

	server.Listener = listener
	server.listen()

	server.IsClosed.Store(false)

	return server, nil
}

func (s *Server) handle(conn net.Conn) error {
	defer conn.Close()

	err := response.WriteStatusLine(conn, response.StatusOK)
	if err != nil {
		return err
	}

	err = response.WriteHeaders(conn, response.GetDefaultHeaders(0))
	if err != nil {
		return err
	}

	return nil
}

func (s *Server) listen() {
	go func() {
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
	}()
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
