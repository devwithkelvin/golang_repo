package main

import "fmt"

func main() {
	fmt.Println("pointers")
	var num int = 10
	fmt.Println("value of the variables is", num)

	myNumber := 23
	var pointer = &myNumber
	fmt.Println(pointer)
	fmt.Println("value stored in the pointer", *pointer)
}
