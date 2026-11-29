package main

import (
	"fmt"
	"net/url"
)

const baseurl = "http://amazon.com/product?name=cologne&paymentid=4ijo4ijoijd"

func main() {
	result, err := url.Parse(baseurl)
	errHandler(err)
	fmt.Println(result.Host)
}

func errHandler(err error) {
	if err != nil {
		panic(err) //hanldes the error
	}
}
