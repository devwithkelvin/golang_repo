package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

const testurl string = "http://localhost:5500"

func main() {
	webrequest()
}

func webrequest() {
	response, err := http.Get(testurl)
	errHandler(err)
	fmt.Println("raw response is ", response.Body)
	defer response.Body.Close() //last function to be called

	databytes, err := ioutil.ReadAll(response.Body)
	errHandler(err)

	content := string(databytes)
	// fmt.Println(content)
	fmt.Println(content)
}
func errHandler(err error) {
	if err != nil {
		panic(err)
	}
}
