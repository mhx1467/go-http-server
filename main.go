package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	messagesFile, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer messagesFile.Close()

	content := make([]byte, 8)

	for {
		_, err = messagesFile.Read(content)
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Fatal(err)
		}

		fmt.Printf("read: %s\n", content)
	}

}
