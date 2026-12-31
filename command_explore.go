package main

import (
	"fmt"
)

func commandExplore(config *config, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("Missing Argument for Area")
	}
	area := args[0]
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s/", area)
	resStruct, err := config.pokeAPI.ExploreArea(url)
	if err != nil {
		return err
	}
	fmt.Printf("Exploring %s\n", resStruct.Location.Name)
	fmt.Println("Found Pokemon:")
	for _, pokemon := range resStruct.PokemonEncounters {
		fmt.Printf("- %s\n", pokemon.Pokemon.Name)
	}
	
	return nil
}