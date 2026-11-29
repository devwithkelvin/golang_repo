package main

import "fmt"

// defer sends a function/operation to a stack
func main() {
	defer add(2, 2)
	defer multiply(3, 8)
	sayhi("kelvin")
}

func add(num int, num2 int) {
	sum := num + num2
	fmt.Println("sum is ", sum)
}
func multiply(num int, num2 int) {
	prod := num * num2
	fmt.Println("product is", prod)
}
func sayhi(u string) {
	fmt.Println("Hello", u)
}
