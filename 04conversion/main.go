package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Welcome to our pizza app")
	fmt.Println("please rate out pizza between 1-5")

	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n') //the \n means keep reading until you hit a new line
	fmt.Println("Thanks for rating,", input)

	numRating, err := strconv.ParseFloat(strings.TrimSpace(input), 64)
	//when you dont use strings.TrimSpace() you will capture the input with a trailing \n

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Added 1 to your rating", numRating+1)
	}
}
