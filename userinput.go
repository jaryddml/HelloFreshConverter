package main

import "fmt"

func firstUserInput(){

	var input int
	fmt.Println("Hello. Welcome To hello fresh recipe converter")
	fmt.Println("1: Add recipe to list. 2: Remove recipe from list. 3: View list. 4: View recipes. 5: View total ingredients")

	fmt.Scan(&input)

	switch input {
	case 1:
		loadRecipe()
		selectRecipe()
	case 2: 
		break
	case 3:
		break
	case 4:
		loadRecipe()
	case 5:
		break
	}
}
