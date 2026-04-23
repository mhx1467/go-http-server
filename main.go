package main

import (
	"fmt"
	"io"
	"log"
	"os"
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

	messagesFile, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer messagesFile.Close()

	messageChan := getLinesChannel(messagesFile)

	for m := range messageChan {
		fmt.Printf("read: %s", m)
	}
}
