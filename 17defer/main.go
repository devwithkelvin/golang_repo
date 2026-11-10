package main

import "fmt"

func main() {
	defer fmt.Println("world")
	defer fmt.Println("one")
	defer fmt.Println("two")
	fmt.Println("Hello")
	myDefer()
}

// functions execution in go works in line by line,
// when defer is brought into the picture it can send some functions into a LIFO queue
// multiple defer statements are thrown into a LIFO queue
func myDefer() {
	for i := 0; 1 < 5; i++ {
		defer fmt.Print(i)
	}
}

//this i will redo , it didnt run
