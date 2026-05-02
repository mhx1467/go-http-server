package server

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"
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

	// dummy read for now to satisfy curl
	buf := make([]byte, 1024)
	_, _ = conn.Read(buf)

	responseString := "HTTP/1.1 200 OK\r\n" +
		"Content-Type: text/plain\r\n" +
		"Content-Length: 13\r\n" +
		"\r\n" +
		"Hello World!"

	_, err := conn.Write([]byte(responseString))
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
