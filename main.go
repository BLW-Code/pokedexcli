package main

import (
	"time"
	"github.com/BLW-Code/pokedexcli/internal/pokeapi"
)
func main() {
	replConfig := config{
		commands: getCommands(),
		pokeAPI: pokeapi.NewPokeAPI(time.Second * 10, time.Minute * 5),
		nextURL: "https://pokeapi.co/api/v2/location-area/",
		prevURL: "",
		pokedex: make(map[string]pokeapi.Pokemon),
	}
	startRepl(&replConfig)
}
