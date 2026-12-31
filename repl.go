package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
	"github.com/BLW-Code/pokedexcli/internal/pokeapi"
)

type config struct {
	commands 	map[string]cliCommand
	pokeAPI		*pokeapi.PokeAPI
	nextURL		string
	prevURL		string
	pokedex		map[string]pokeapi.Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(config *config, args []string) error
}



func getCommands() map[string]cliCommand {
	var commands = map[string]cliCommand{
	    "exit": {
	        name:        "exit",
	        description: "Exit the Pokedex",
	        callback:    commandExit ,
	    },
	    "help": {
	    	name:		 "help",
	     	description: "Displays a help message",
	      	callback: 	commandHelp,
	    },
		"map": {
			name:		"map",
			description: "Displays next 20 locations",
			callback: commandMap,
		},
		"mapb": {
			name:		"mapb",
			description: "Displays prev 20 locations",
			callback: commandMapB,
		},
		"explore": {
			name:		"explore",
			description: "Displays pokemon in given area",
			callback: commandExplore,
		},
		"catch": {
			name: 		"catch",
			description: "Attempts to catch a pokemon",
			callback: commandCatch,
		},
		"inspect": {
			name:		"inspect",
			description: "see the details of a cuaght pokemon",
			callback: commandInspect,
		},
		"pokedex": {
			name:		"pokedex",
			description: "view all caught pokemon",
			callback: commandPokedex,
		},
	}
	return commands
}

func cleanInput(text string) []string {
	parts := strings.Fields(text)

	for i, s := range parts {
		parts[i] = strings.ToLower(s)
	}
	return parts
}

func startRepl(config *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		userCommand := scanner.Text()
		cleanedCommand := cleanInput(userCommand)
		optionArgs := slices.Clone(cleanedCommand[1:])

		value, ok := config.commands[cleanedCommand[0]]; if ok {
			err := value.callback(config, optionArgs)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown Command")
		}
	}
}