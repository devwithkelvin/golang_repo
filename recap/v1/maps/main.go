package main

import "fmt"

func main() {
	fmt.Println("maps in golang")

	users := make(map[string]string)
	users["kk"] = "kelvin kariuki"
	users["XV"] = "xyvie lyons"

	fmt.Println(users["kk"])
	fmt.Println(users["XV"])

}
