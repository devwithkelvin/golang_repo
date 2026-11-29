package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

const url = "http://127.0.0.1:5500/index.html"

func main() {
	response, err := http.Get(url)
	handleErr(err) //parsinge error to an external handler
	fmt.Printf("type of response is %T \n", response)
	defer response.Body.Close()

	databytes, err := ioutil.ReadAll(response.Body)
	handleErr(err)
	content := string(databytes)
	fmt.Println(content)
}

func handleErr(err error) {
	if err != nil {
		panic(err)
	}
}
