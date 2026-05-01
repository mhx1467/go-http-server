package main

import (
	"fmt"
	"log"
	"net"

	"github.com/mhx1467/httpfromtcp/internal/request"
)

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:42069")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println("User connection has been accepted.")

		r, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("Request line:\n- Method: %s\n- Target: %s\n- Version: %s\n", r.RequestLine.Method, r.RequestLine.RequestTarget, r.RequestLine.HttpVersion)
		fmt.Printf("Headers:\n")
		for key, value := range r.Headers {
			fmt.Printf("- %s: %s\n", key, value)
		}

		fmt.Printf("Body:\n%s\n", string(r.Body))

		fmt.Println("User connection has been closed")
	}
}
