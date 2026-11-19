package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

const url = "https://devwithkelvin.netlify.app" //define the url

func man() {
	fmt.Println("LCO web request")

	response, err := http.Get(url) //use the http method

	if err != nil {
		panic(err)
	}
	fmt.Printf("type of response is %T \n", response)
	//fmt.Println("response is", response)

	defer response.Body.Close() //my responsibility to close the connection

	databytes, err := ioutil.ReadAll(response.Body)
	if err != nil {
		panic(err)
	}
	content := string(databytes)
	fmt.Println(content)

}
func main() {
	fmt.Println("LCO web request")

	response, err := http.Get(url) //use the http method

	if err != nil {
		panic(err)
	}
	fmt.Printf("type of response is %T \n", response)
	//fmt.Println("response is", response)

	defer response.Body.Close() //my responsibility to close the connection

	databytes, err := ioutil.ReadAll(response.Body)
	if err != nil {
		panic(err)
	}
	content := string(databytes)
	fmt.Println(content)

}
