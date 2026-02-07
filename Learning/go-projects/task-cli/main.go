package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func getName() (string, error) {
	fmt.Print("Enter your name: ")

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(input), nil
}

func main() {
	name, err := getName()
	if err != nil || name == "" {
		fmt.Println("Hello, stranger")
		return
	}

	fmt.Println("Hello,", name)
}
