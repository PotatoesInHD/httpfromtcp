package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		log.Fatalf("failed to open file: %v", err)
	}
	defer file.Close()

	currentLineContents := ""
	data := make([]byte, 8)
	for {
		n, err := file.Read(data)
		if err != nil {
			if currentLineContents != "" {
				fmt.Printf("read: %s\n", currentLineContents)
				currentLineContents = ""
			}
			if errors.Is(err, io.EOF) {
				break
			}
			fmt.Printf("error: %v\n", err)
			break
		}

		parts := strings.Split(string(data[:n]), "\n")
		for i := 0; i < len(parts)-1; i++ {
			fmt.Printf("read: %s\n", currentLineContents+parts[i])
			currentLineContents = ""
		}
		currentLineContents += parts[len(parts)-1]
	}
}
