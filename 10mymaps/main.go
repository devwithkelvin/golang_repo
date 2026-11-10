package main

import "fmt"

func main() {
	fmt.Println("maps in golang")

	languages := make(map[string]string) //[string]string ->means that i will have string key and string value
	languages["JS"] = "javascript"
	languages["RB"] = "ruby"
	languages["PY"] = "python"

	fmt.Println("list of all languages", languages)
	fmt.Println("JS shorts for:", languages["JS"])

	//deleting some values
	delete(languages, "RB")
	fmt.Println("list of all languages", languages)

	// loops are interesting in golang
	//this is a foreach loop
	for key, value := range languages {
		fmt.Printf("for key %v, value is %v\n", key, value)
	}

}

//maps stores things in key value pairs
