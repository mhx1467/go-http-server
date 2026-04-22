package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	const TARGET_N_BYTES = 8
	messagesFile, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer messagesFile.Close()

	currentLine := ""
	content := make([]byte, TARGET_N_BYTES)
	for {
		_, err = messagesFile.Read(content)
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatal(err)
		}

		stringMessage := string(content[:TARGET_N_BYTES])
		parts := strings.Split(stringMessage, "\n")

		if len(parts) == 1 {
			currentLine += strings.Join(parts, " ")
			continue
		}

		for _, part := range parts[:len(parts)-1] {
			currentLine += part
		}

		fmt.Printf("read: %s\n", currentLine)
		currentLine = parts[len(parts)-1]
	}
}
