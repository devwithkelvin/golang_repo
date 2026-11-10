package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
)

func main() {
	fmt.Println("Welcome to files in golang")
	//writing to a file
	conent := "This needs to go into a file -devwithkelvin.netlify.app"

	file, err := os.Create("./mylcogofile.txt") //os.create("./pathname")

	//if there is an error, if it is having sth
	checkNilError(err)

	//writing
	length, err := io.WriteString(file, conent)

	// if err != nil {
	// 	panic(err)
	// }

	checkNilError(err)
	fmt.Println("length is", length)
	defer file.Close()
	readFile("./mylcogofile.txt")
}

// reading the file
func readFile(filname string) {
	databyte, err := ioutil.ReadFile(filname)
	checkNilError(err)
	fmt.Println("Text data inside the file is \n", string(databyte))
}

// global error checker
func checkNilError(err error) {
	if err != nil {
		panic(err)
	}
}
