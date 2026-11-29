package main

import "fmt"

type Admin struct {
	name     string
	role     string
	email    string
	password string
}

func main() {
	user := make(map[string]interface{})
	user["name"] = "kelvin"
	user["role"] = "user"
	user["isloggedin"] = true
	localAdmin := []Admin{
		{"admin001", "super admin", "admin@admin.ai", "9399994"},
	}

	fmt.Printf("type of user is %T \n", user)
	fmt.Println(user)
	fmt.Println(localAdmin)

}
