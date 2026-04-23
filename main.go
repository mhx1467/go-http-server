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
		n, err := messagesFile.Read(content)

		if n > 0 {
			stringMessage := string(content[:n])
			parts := strings.Split(stringMessage, "\n")

			for i := 0; i < len(parts)-1; i++ {
				currentLine += parts[i]
				fmt.Printf("read: %s\n", currentLine)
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
		fmt.Printf("read: %s\n", currentLine)
	}
}
