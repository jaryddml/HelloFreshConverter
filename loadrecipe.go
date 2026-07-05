package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)


func loadRecipe(path string){
	recipeJson, err := os.Open(path)

	if err != nil{
		fmt.Println(err)
	}
	defer recipeJson.Close()

	byteValue, err := io.ReadAll(recipeJson)
	if err != nil{
		fmt.Println(err)
		return 
	}

	var recipes Recipes

	err = json.Unmarshal(byteValue, &recipes)
	if err != nil{
		fmt.Println(err)
	}

	for i, recipe := range recipes.Recipes{
		fmt.Printf("%v, %v\n", i+1,  recipe.Name)
	}

}



func selectRecipe(chosenRecipeList Recipes, path string) Recipes{

	var choice int
	var selectedRecipe Recipe
	recipeJson, err := os.Open(path)

	if err != nil{
		fmt.Println(err)
	}
	defer recipeJson.Close()

	byteValue, err := io.ReadAll(recipeJson)
	if err != nil{
		fmt.Println(err)
		return chosenRecipeList
	}

	var recipes Recipes

	err = json.Unmarshal(byteValue, &recipes)
	if err != nil{
		fmt.Println(err)
	}

	fmt.Println("Which meal to add to shopping list?")
	fmt.Scanln(&choice)
	if choice > len(recipes.Recipes){
		fmt.Println("invalid choice")
		return chosenRecipeList
	}

	selectedRecipe = recipes.Recipes[choice-1]
	chosenRecipeList.Recipes = append(chosenRecipeList.Recipes, selectedRecipe)
	fmt.Printf("%v added to list\n", selectedRecipe.Name)
	
	reprompUser(chosenRecipeList)

	
	for _, recipe := range chosenRecipeList.Recipes{
		fmt.Println(recipe.Name)
	}
	return chosenRecipeList
}


func reprompUser(r Recipes){
	var reprompt int
	path := "recipe.json"

	fmt.Println("Would you like to add more to your list? 1: yes. 2: no")
	fmt.Scanln(&reprompt)
	switch reprompt {
	case 1:
		selectRecipe(r, path)
	case 2:
		if fileExists("chosen_recipes.json", r){
			writeListToFile(r)
		} else{
			createListtoFile(r)
		}
	default:
		fmt.Println("not valid choice")
		return
	}
}


func writeListToFile(r Recipes){
	file, err := os.OpenFile("chosen_recipes.json", os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil{
		fmt.Println(err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("","	")

	err = encoder.Encode(r)
	if err != nil{
		fmt.Println(err)
	}

	DataByItem := make(map[string]Recipe)

	for _, recipe := range recipe.Recipes{
		
	}// WIP


}

func createListtoFile(list Recipes){
	file, err := os.Create("chosen_recipes.json")

	if err != nil{
		fmt.Println(err)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("","	")

	err = encoder.Encode(list)
	if err != nil{
		fmt.Println(err)
		return
	}
}

func fileExists(path string, list Recipes) bool{
	_, err := os.Stat(path)
	if err == nil {
		return true
	}
	createListtoFile(list)
	return false
	
}


func removeRecipeFromList(path string){
	_,  err := os.Stat(path)
	if err != nil{
		fmt.Println("No list")
	}
	chosenRecipes, err := os.Open(path)
	if err != nil{
		fmt.Println(err)
	}
	defer chosenRecipes.Close()

	byteValue, err := io.ReadAll(chosenRecipes)
	if err != nil{
		fmt.Println(err)
		return
	}

	var recipes Recipes

	err = json.Unmarshal(byteValue, &recipes)
	if err != nil{
		fmt.Println(err)
		return
	}

	recipesByName := make(map[string]Recipe)

	for _, recipe := range recipes.Recipes{
		recipesByName[recipe.Name] = recipe
	}


	var data map[string]any

	err = json.Unmarshal(byteValue, &data)
	if err != nil{
		fmt.Println(err)
	}

	pathToChosenList := "chosen_recipes.json"

	loadRecipe(pathToChosenList)

}


type Recipes struct{
	Recipes []Recipe `json:"recipes"`
}

type Recipe struct{
	Name string `json:"name"`
	Ingredients []Ingredient `json:"ingredients"`
}

type Ingredient struct{
	Name string `json:"name"`
	Amount any `json:"amount"`
	Unit any `json:"unit"`
	Replenishable bool `json:"replenishable"`
}

type ShoppingList struct{
	ShoppingList []Ingredient
}

