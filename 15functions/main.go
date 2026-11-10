package main

import "fmt"

// writing function isnside functions is not allowed
func main() {
	fmt.Println("welcom to functions in golang")
	greeter()
	result := adder(3, 5)

	fmt.Println("result is: ", result)
	proResult := proAdder(2, 3, 4, 5, 10, 7, 8)
	fmt.Println(proResult)
}

func adder(valOne int, valTwo int) int {
	return valOne + valTwo
}
func proAdder(values ...int) int {
	total := 0
	for _, val := range values {
		total += val
	}
	return total
}

func greeter() {
	fmt.Println("hello from golang")
}
