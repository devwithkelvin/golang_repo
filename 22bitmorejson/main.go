package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string `json:"coursename"` //this baclticks are used to modify how the responses appear
	Price    int
	Platform string   `json:"website"`
	Password string   `json:"-"` // - to show that is wont be printed
	Tags     []string `json:"tags,omitempty"`
}

//this video is aboout converting data to json( textbook called encoding of json)

func main() {
	//EncodeJson()
	DecodeJson()
}

// converting data into JSON
func EncodeJson() {
	lcoCourses := []course{
		{"reactjs bootcamp", 299, "learncodeonlin.in", "abc123", []string{"webdev", "js"}},
		{"MERN bootcamp", 299, "learncodeonlin.in", "abc321", []string{"fullstack", "js"}},
		{"angular bootcamp", 299, "learncodeonlin.in", "erd628", nil},
	}
	//package this data as JSON data
	finalJson, err := json.MarshalIndent(lcoCourses, "", "\t") //json.MarshalIndent() ->will print with properformatting and json indentations
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s\n", finalJson)
}

// how to consume json
func DecodeJson() {
	jsonDataFromWeb := []byte(`
{
                "coursename": "reactjs bootcamp",
                "Price": 299,
                "website": "learncodeonlin.in",
                "tags": ["webdev","js"]
        }
`)

	var lcoCourse course //variable of the type of the struct created

	checkValid := json.Valid(jsonDataFromWeb) //checking its valid in boolean
	if checkValid {
		fmt.Println("JSON was valid")
		json.Unmarshal(jsonDataFromWeb, &lcoCourse) //passing a refenence
		fmt.Printf("%#v\n", lcoCourse)
	} else {
		fmt.Println("JSON WAS NOT VALID")
	}

	//some cases where you just want to add data to key value pairs
	var myOnlineData map[string]interface{}
	json.Unmarshal(jsonDataFromWeb, &myOnlineData)
	fmt.Printf("%#v\n", myOnlineData)

}
