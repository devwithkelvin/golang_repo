package main

import "fmt"

// contants
const LoginToken string = "fwejoeofjipjfefoui" //capitalization maens that this is a public variable

func main() {
	var username string = "kelvin"
	fmt.Println(username)
	fmt.Printf("variable is of type: %T \n", username)

	var isLoggedIn bool = true
	fmt.Println(isLoggedIn)
	fmt.Printf("variable is of type: %T \n", isLoggedIn)

	var smallVal float32 = 256
	fmt.Println(smallVal)
	fmt.Printf("variable is of type: %T \n", smallVal)

	//default values & some aliases
	var anotherVariable int
	fmt.Println(anotherVariable)
	fmt.Printf("variable is of type: %T \n", anotherVariable)

	//implicit type
	var website = "devwithkelvin.netlify.app"
	fmt.Println(website)

	//no var style
	numberOfUsers := 20 //only works inside the a function
	fmt.Println(numberOfUsers)

	//login token
	fmt.Println(LoginToken)
	fmt.Printf("variable is of type: %T \n", LoginToken)

}
