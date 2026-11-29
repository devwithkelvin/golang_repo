package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter your name:")

	input, err := reader.ReadString('\n')
	errHandler(err)
	sayhi(input)
}

func sayhi(name string) {
	fmt.Println("Hello", name)
}

func errHandler(err error) {
	if err != nil {
		panic(err)
	}
}
