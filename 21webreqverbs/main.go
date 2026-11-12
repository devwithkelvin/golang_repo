package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
)

func main() {
	fmt.Println("welcome to web verb video - LCO")
	//PerformGetRequest()
	// performPostJsonRequest()
	performPostFormRequest()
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

func performPostJsonRequest() {
	const myurl = "http://localhost:3000/post"

	//json payload
	requestBody := strings.NewReader(`
	{
	"courseName":"lets go with golang",
	"price":0,
	"platform":"learncodeonline.in"
	}
	`)
	response, err := http.Post(myurl, "application/json", requestBody)
	//http.post(url,"format",requestbody)

	if err != nil {
		panic(err)
	}
	defer response.Body.Close()
	content, _ := ioutil.ReadAll(response.Body)
	fmt.Println(string(content))
}

func performPostFormRequest() {
	const myurl = "http://localhost:3000/postForm"

	//formData
	data := url.Values{}
	data.Add("firstname", "kelvin")
	data.Add("lastname", "kariuki")
	data.Add("email", "kelvin@go.org")

	response, err := http.PostForm(myurl, data)

	if err != nil {
		panic(err)
	}
	defer response.Body.Close()
	content, _ := ioutil.ReadAll(response.Body)

	fmt.Println(string(content))
}
