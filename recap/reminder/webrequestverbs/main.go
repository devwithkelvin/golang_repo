package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

func main() {
	fmt.Println("welcome to web verb video - LCO")
	// performGetRequest()
	performPostRequest()
}

func performGetRequest() {
	const baseurl = "http://localhost:3000"
	response, err := http.Get(baseurl)
	errHandler(err)
	defer response.Body.Close()
	//when a web request is done, the response is in the form of bytes
	byteCount, err := ioutil.ReadAll(response.Body)
	errHandler(err)
	fmt.Println(byteCount)
	content := string(byteCount)
	fmt.Println(content)
}

func performPostRequest() {
	const myurl string = "http://localhost:3000/post"

	//json payload
	requestbody := strings.NewReader(`
    {
	"name":"kelvin",
	"age":"30",
	"marital status":"single"
	}
	`)

	response, err := http.Post(myurl, "application/json", requestbody)
	errHandler(err)
	defer response.Body.Close()
	content, err := ioutil.ReadAll(response.Body)
	errHandler(err)
	fmt.Println("response in strings form", string(content))
}

func errHandler(err error) {
	if err != nil {
		panic(err)
	}
}
