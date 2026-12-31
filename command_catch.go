package main

import (
	"fmt"
	"math"
	"math/rand"
)

type DropCurve struct {
	PMax   float64 // drop chance at MinLvl
	PFloor float64 // chance never goes below this
	MinLvl int     // lowest level in the system
	MaxLvl int     // highest level in the system
	Tau    float64 // decay speed (larger = gentler)
}

var catchCurve = DropCurve{
		PMax:   0.90,
		PFloor: 0.05,
		MinLvl: 30,
		MaxLvl: 650,
		Tau:    150,
}

func (c DropCurve) Chance(level int) float64 {
	if level < c.MinLvl {
		level = c.MinLvl
	}
	if level > c.MaxLvl {
		level = c.MaxLvl
	}
	x := float64(level - c.MinLvl)
	return c.PFloor + (c.PMax-c.PFloor)*math.Exp(-x/c.Tau)
}

func (c DropCurve) TryCatch(level int) bool {
	return rand.Float64() < c.Chance(level)
}

func SolveTau(pMax, pFloor, pEnd float64, minLvl, maxLvl int) float64 {
	return float64(maxLvl-minLvl) / math.Log((pMax-pFloor)/(pEnd-pFloor))
}

func commandCatch(config *config, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("Missing Argument for Pokemon")
	}
	pokemon := args[0]
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s/", pokemon)
	pokemonStruct, err := config.pokeAPI.GetPokemon(url)
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonStruct.Name)
	pokemonBase := pokemonStruct.BaseExperience

	
	if catchCurve.TryCatch(pokemonBase) {
		fmt.Printf("%s was caught!\n", pokemonStruct.Name)
		config.pokedex[pokemonStruct.Name] = pokemonStruct
	} else {
		fmt.Printf("%s escaped!\n", pokemonStruct.Name)
	}
	
	
	return nil
}