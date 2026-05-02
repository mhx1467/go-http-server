package main

import (
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/mhx1467/httpfromtcp/internal/request"
	"github.com/mhx1467/httpfromtcp/internal/response"
	"github.com/mhx1467/httpfromtcp/internal/server"
)

const port = 42069

func dummyHandler(w io.Writer, req *request.Request) *server.HandlerError {
	if req.RequestLine.RequestTarget == "/yourproblem" {
		return &server.HandlerError{
			StatusCode:    response.StatusBadRequest,
			StatusMessage: "Your problem is not my problem\n",
		}
	}

	if req.RequestLine.RequestTarget == "/myproblem" {
		return &server.HandlerError{
			StatusCode:    response.StatusInternalServerError,
			StatusMessage: "Woopsie, my bad\n",
		}
	}

	w.Write([]byte("All good, frfr\n"))

	return nil
}

func main() {
	server, err := server.Serve(port, dummyHandler)
	if err != nil {
		log.Fatalf("Error when starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port:", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Server gracefully stopped")
}
