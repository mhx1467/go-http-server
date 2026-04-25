package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	srcAddr, err := net.ResolveUDPAddr("udp", ":9090")
	if err != nil {
		log.Fatal(err)
	}
	destAddr, err := net.ResolveUDPAddr("udp", ":42069")
	if err != nil {
		log.Fatal(err)
	}

	conn, err := net.DialUDP("udp", srcAddr, destAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	buffReader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")
		input, err := buffReader.ReadString('\n')
		if err != nil {
			log.Println(err)
			continue
		}

		_, err = conn.Write([]byte(input))
		if err != nil {
			log.Println(err)
			continue
		}

	}
}
