package main

import "fmt"

func main() {
	fmt.Println("if else in golang")

	loginCount := 10

	var result string
	if loginCount < 10 {
		result = "regular user"
	} else if loginCount > 10 {
		result = "watch out"
	} else {
		result = "Exactly 10 login count"
	}
	fmt.Println(result)

}
