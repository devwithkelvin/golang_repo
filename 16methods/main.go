package main

import "fmt"

func main() {
	fmt.Println("structs in golang")
	//no inheritance in golang: no super or parent
	kelvin := User{"kelvin", "kelvin@go.ai", true, 10}
	// var user User = User{"mike", "mike@dev.com", false, 40}
	fmt.Println(kelvin)
	kelvin.GetStatus()
	kelvin.NewMail()
	fmt.Printf("user details are %+v\n", kelvin)
}

type User struct {
	Name   string
	Email  string
	Status bool
	Age    int
}

//there is no inheritance

// method definition
func (u User) GetStatus() {
	fmt.Println("Is user active: ", u.Status)
}
func (u User) NewMail() {
	u.Email = "test@go.dev"
	fmt.Println("email of this user is:", u.Email)
}
