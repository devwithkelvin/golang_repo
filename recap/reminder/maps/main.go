package main

import "fmt"

func main() {
	car := map[string]string{"brand": "ford", "model": "mustang", "year": "2020"}
	fmt.Println(car)
	fmt.Printf("\t%v\n", car)
	//bike
	//creating a map using make keyword
	var bike = make(map[string]string)
	bike["model"] = "kawasaki"
	bike["cc"] = "1000"
	bike["color"] = "red"
	fmt.Println(bike)

	var student = make(map[string]any)
	fmt.Println(len(student))
	//by default a map length/value is nil before you assign values into it
}

//maps aare used in go to store data in key value pairs
