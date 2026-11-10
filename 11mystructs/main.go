package main

import "fmt"

func main() {
	fmt.Println("structs in golang")
	//no inheritance in golang: no super or parent
	kelvin := User{"kelvin", "kelvin@go.ai", true, 10}
	// var user User = User{"mike", "mike@dev.com", false, 40}
	fmt.Println(kelvin)
	fmt.Printf("user details are %+v\n", kelvin)
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

//there is no inheritance
