package main

import (
	"fmt"
)

func commandMap(config *config, args []string) error {
	url := config.nextURL
	if url == "" {
		fmt.Println("You're on the last page")
		return nil
	}
	resStruct, err := config.pokeAPI.GetLocationAreas(url)
	if err != nil {
		return err
	}
	
	config.nextURL = resStruct.Next
	config.prevURL = resStruct.Previous
	for _, area := range resStruct.Results {
		fmt.Println(area.Name)
	}
	
	return nil
}