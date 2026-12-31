package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

const (
	inputFilePath = "messages.txt"
)

func main() {
	file, err := os.Open(inputFilePath)
	if err != nil {
		log.Fatalf("failed to open %s: %v", inputFilePath, err)
	}

	fmt.Printf("Reading data from %s\n", inputFilePath)
	fmt.Println("=====================================")

	stringCh := getLinesChannel(file)
	for line := range stringCh {
		fmt.Printf("read: %s\n", line)
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {

	stringCh := make(chan string)
	go func() {
		defer f.Close()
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
