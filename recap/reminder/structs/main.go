package main

import "fmt"

// declare the struct
type User struct {
	name  string
	email string
	id    int
}
type Admin struct {
	adminId  string
	email    string
	password string
}

func main() {
	user1 := User{"kelvin", "kelvin@gmail.com", 232313}
	admin1 := Admin{"admin001", "admin@admin.ke", "ofwuefhpwijf"}
	fmt.Println(user1)
	fmt.Println(admin1)
}
