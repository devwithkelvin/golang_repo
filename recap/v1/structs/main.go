package main

import "fmt"

type User struct {
	name       string
	id         int
	isLoggedin bool
}

func main() {
	user_1 := User{"kelvin", 1200, true}

	fmt.Println(user_1)
	user_1.GetStatus()
}

// method declaration
func (u User) GetStatus() {
	fmt.Println("user status in the application", u.isLoggedin)
}
