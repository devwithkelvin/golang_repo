package main

import (
	"fmt"
	"net/url"
)

const myurl string = "https://amazon.com/products?productname=book&paymentid=3089239038"

func main() {
	result, err := url.Parse(myurl)
	handleErr(err)
	fmt.Println(result.Host)
}

func handleErr(err error) {
	if err != nil {
		panic(err)
	}
}
