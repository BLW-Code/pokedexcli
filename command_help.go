package main
import (
	"fmt"
)

func commandHelp(config *config, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, command := range config.commands {
		fmt.Printf("\n%s: %s", command.name, command.description)
	}
	fmt.Println("")
	return nil
}