package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("Enter your command: ")
	if ok := scanner.Scan(); !ok {
		fmt.Println("Input error")
		return
	}

	text := scanner.Text()

	fmt.Println(text)
}