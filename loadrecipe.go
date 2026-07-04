package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)


func loadRecipe(){
	recipeJson, err := os.Open("recipe.json")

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



func selectRecipe(){

	var choice int
	var chosenRecipeList Recipes
	var selectedRecipe Recipe
	recipeJson, err := os.Open("recipe.json")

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

	fmt.Println("Which meal to add to shopping list?")
	fmt.Scanln(&choice)
	if choice > len(recipes.Recipes){
		fmt.Println("invalid choice")
		return
	}

	selectedRecipe = recipes.Recipes[choice-1]
	chosenRecipeList.Recipes = append(chosenRecipeList.Recipes, selectedRecipe)
	fmt.Printf("%v added to list\n", selectedRecipe.Name)
	
	reprompUser(selectedRecipe)

	
	for _, recipe := range chosenRecipeList.Recipes{
		fmt.Println(recipe.Name)
	}
}


func reprompUser(r Recipe){
	var reprompt int

	fmt.Println("Would you like to add more to your list? 1: yes. 2: no")
	fmt.Scanln(&reprompt)
	switch reprompt {
	case 1:
		selectRecipe()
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


func writeListToFile(r Recipe){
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
}

func createListtoFile(list Recipe){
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

func fileExists(path string, list Recipe) bool{
	_, err := os.Stat(path)
	if err == nil {
		return true
	}
	createListtoFile(list)
	return false
	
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

