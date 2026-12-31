package main

import "fmt"

func commandPokedex(config *config, args []string) error {
	if len(config.pokedex) < 1 {
		fmt.Println("You haven't caught anything! Go catch 'em all!")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for key, _ := range config.pokedex {
		fmt.Printf("-%s\n", key)
	}

	return nil
}