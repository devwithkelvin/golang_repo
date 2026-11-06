package main

import "fmt"

func main() {
	fmt.Println("Welcome to a class in pointers")

	var pointer *int //* means its a pointer
	fmt.Println("value of the pointer is ", pointer)

	myNumber := 23      //normal variable declaration
	var ptr = &myNumber //pointer of the variable

	fmt.Println("value of actual pointer is", ptr)  //pointer
	fmt.Println("value of actual pointer is", *ptr) //value
	*ptr = *ptr * 2
	fmt.Println("new value is", *ptr)
}

//a pointer is a varibale that stores memory addresses of another value rather than itself
