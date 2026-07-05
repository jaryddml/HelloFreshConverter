package main

import "fmt"

func firstUserInput(){
	pathToChosen := "chosen_recipes.json"
	pathToRecipeList := "recipe.json"
	var input int
	fmt.Println("1: Add recipe to list. 2: Remove recipe from list. 3: View list. 4: View recipes. 5: View total ingredients")

	fmt.Scan(&input)

	switch input {
	case 1:
		loadRecipe(pathToRecipeList)
		selectRecipe(chosenRecipeList, pathToRecipeList)
	case 2: 
		removeRecipeFromList(pathToChosen)
	case 3:
		break
	case 4:
		loadRecipe(pathToRecipeList)
	case 5:
		break
	}
}
