package main

import (
	"fmt"
	"net/url"
)

const myurl string = "https://lco.dev/learn?coursename=reactjs&paymentid=frfuhrjofijf"

func main() {
	fmt.Println("welcome to handling urls in golang")
	// fmt.Println(myurl)
	result, _ := url.Parse(myurl) //parses the url to get items from the URL

	fmt.Println(result.Scheme)
	fmt.Println(result.Host)
	fmt.Println(result.Path)
	fmt.Println(result.RawQuery)
	fmt.Println(result.Port())

	qparams := result.Query()
	fmt.Printf("the type of query params are %T \n", qparams)

	fmt.Println(qparams["coursename"])
	fmt.Println(qparams["paymentid"])

	partsOfUrl := &url.URL{
		Scheme:   "https",
		Host:     "devwithkelvin.app",
		Path:     "/blog",
		RawQuery: "user=kelvin",
	}
	anotherUrl := partsOfUrl.String()
	fmt.Println(anotherUrl)
}

//parsing url ->extracting information
