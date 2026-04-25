package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	linesChan := make(chan string)

	const TARGET_N_BYTES = 8
	currentLine := ""
	content := make([]byte, TARGET_N_BYTES)

	go func() {
		defer close(linesChan)

		for {
			n, err := f.Read(content)

			if n > 0 {
				stringMessage := string(content[:n])
				parts := strings.Split(stringMessage, "\n")

				for i := 0; i < len(parts)-1; i++ {
					currentLine += parts[i]
					linesChan <- fmt.Sprintf("%s\n", currentLine)
					currentLine = ""
				}

				currentLine += parts[len(parts)-1]
			}

			if err != nil {
				if err == io.EOF {
					break
				}
				log.Fatal(err)
			}
		}

		if currentLine != "" {
			linesChan <- fmt.Sprintf("%s\n", currentLine)
		}
	}()

	return linesChan
}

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

		dataChan := getLinesChannel(conn)
		for m := range dataChan {
			fmt.Printf("read: %s", m)
		}

		fmt.Println("User connection has been closed")
	}
}
