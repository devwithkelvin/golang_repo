package main

import "fmt"

func main() {
	var name string = "mikael"
	fmt.Println(name)
	var pointer = &name
	fmt.Println("memory adress is", pointer)
	fmt.Println("decoded value is", *pointer)
}
