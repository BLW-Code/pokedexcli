package main
import (
	"fmt"
)

func commandInspect(config *config, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("Missing Argument for Pokemon")
	}
	pokemon := args[0]
	value, ok := config.pokedex[pokemon]; if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", value.Name)
	fmt.Printf("Height: %d\n", value.Height)
	fmt.Printf("Name: %d\n", value.Weight)
	fmt.Println("Stats:")
	for _, stat := range value.Stats {
		fmt.Printf("-%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, pType := range value.Types {
		fmt.Printf("-%s\n", pType.Type.Name)
	}

	return nil
}