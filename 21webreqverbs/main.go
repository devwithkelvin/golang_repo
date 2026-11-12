package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

func main() {
	fmt.Println("welcome to web verb video - LCO")
	PerformGetRequest()
}

func PerformGetRequest() {
	const myurl = "http://localhost:3000/get"

	response, err := http.Get(myurl) //http.Get(url) ->store into a variable (response) -> the variable response is an object that has many parameters inside eg response.Body.Close()
	if err != nil {
		panic(err)
	}
	defer response.Body.Close() //defer means that this function will be called at the very end of the program
	fmt.Println("status code: ", response.StatusCode)
	fmt.Println("content lenght is: ", response.ContentLength)

	//fmt.Println(string(content))

	var responseString strings.Builder
	content, _ := ioutil.ReadAll(response.Body) // ioutil reads the response body
	byteCount, _ := responseString.Write(content)
	fmt.Println("bytecount is: ", byteCount)
	fmt.Println(responseString.String())

}
