package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	welcome := "welcome to user input"
	fmt.Println(welcome)

	//reader (we want to read input from the user)
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter the rating of our pizza:")

	//comma ok syntax || error okay
	input, _ := reader.ReadString('\n')
	fmt.Println("Thanks for rating", input)
	fmt.Printf("Type of this rating: %T \n", input)
}
