package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

const (
	inputFilePath = "messages.txt"
	port          = ":42069"
)

func main() {
	listener, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("failed to listen start listener: %v\n", err)
	}
	defer listener.Close()
	fmt.Println("Listening for TCP traffic on port", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatalf("failed to listen accept listener: %v\n", err)
		}
		fmt.Println("tcp connection has been accepted from:", conn.RemoteAddr())

		stringCh := getLinesChannel(conn)
		for line := range stringCh {
			fmt.Println(line)
		}
		fmt.Println("tcp connection to", conn.RemoteAddr(), "has been closed")
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {

	stringCh := make(chan string)
	go func() {
		defer close(stringCh)
		currentLineContents := ""
		data := make([]byte, 8)
		for {
			n, err := f.Read(data)
			if err != nil {
				if currentLineContents != "" {
					stringCh <- currentLineContents
					currentLineContents = ""
				}
				if errors.Is(err, io.EOF) {
					return
				}
				fmt.Printf("error: %v\n", err)
				return
			}

			parts := strings.Split(string(data[:n]), "\n")
			for i := 0; i < len(parts)-1; i++ {
				stringCh <- currentLineContents + parts[i]
				currentLineContents = ""
			}
			currentLineContents += parts[len(parts)-1]
		}
	}()
	return stringCh
}
