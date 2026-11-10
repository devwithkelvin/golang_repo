package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("welcome to the video on slices")
	var fruitList = []string{"apple", "tomato", "peach"}
	fruitList = append(fruitList, "banana", "mango")
	fmt.Printf("Type of fruitlist is %T \n", fruitList)
	fmt.Println(fruitList)

	fruitList = append(fruitList[1:3]) //printing ranges
	fmt.Println(fruitList)

	//using different syntax
	highScore := make([]int, 4) //array declared using make() method
	highScore[0] = 234
	highScore[1] = 345
	highScore[2] = 465
	highScore[3] = 867
	// highScore[4] = 860
	highScore = append(highScore, 555, 666, 321)
	fmt.Println(highScore)

	//sorting (available in slices and not in arrays)
	// sort.Ints(highScore)
	// fmt.Println(highScore)
	fmt.Println(sort.IntsAreSorted(highScore))
}
