package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	// "strconv"
	// "strings"
)

func main() {
	welcome := "welcome to user input"
	fmt.Println(welcome)

	reader := bufio.NewReader(os.Stdin) //reads the input from the user
	fmt.Println("Enter your name: ")

	input, _ := reader.ReadString('\n')

	reader2 := bufio.NewReader(os.Stdin)
	fmt.Println("Enter your age")
	ageInput, _ := reader2.ReadString('\n')
	numAge, err := strconv.ParseFloat(strings.TrimSpace(ageInput), 64)
	if err != nil {
		panic(err)
	}
	greetUser(input, int(numAge))

}

func greetUser(name string, age int) {
	fmt.Print("Hi, how are you ", name)
	fmt.Println(" You are of age", age)
}
