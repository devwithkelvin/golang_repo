package main

import (
	"fmt"
)

type Admin struct {
	name  string
	email string
	role  string
}

func main() {
	user_1 := Admin{"admin001", "admin001@gmail.com", "super admin"}
	fmt.Println(user_1.role)
	fmt.Println(user_1)
	user_1.logIn()
}

func (a Admin) logIn() {
	a.role = "logged in admin"
	defer fmt.Println(a.role)
}

//methods are just formed from giving structs to functions
