package main

import (
	"errors"
	"fmt"
	"os"

	"pokedexcli/internal/pokecache"
)

const api = "https://pokeapi.co/api/v2/location-area/"

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

type config struct {
	Next     string
	Previous string
	Cache    pokecache.Cache
	Pokedex  map[string]Pokemon
}

func commandExit(cfg *config, args ...string) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args ...string) error {
	fmt.Print("Welcome to the Pokedex!\nUsage:\n\nhelp: Displays a help message\nexit: Exit the Pokedex\n")
	return nil
}

func commandMap(cfg *config, args ...string) error {
	if cfg.Next == "" {
		getLocations(api, cfg)
	} else {
		getLocations(cfg.Next, cfg)
	}
	return nil
}

func commandMapb(cfg *config, args ...string) error {
	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	getLocations(cfg.Previous, cfg)
	return nil
}

func commandExplore(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("Not enough or to many arguments")
	}
	if len(args) > 1 {
		return errors.New("Too many arguments")
	}
	areaName := api + args[0]
	fmt.Printf("Exploring %s...\n", args[0])
	getPokemonsFromLocation(areaName, cfg)
	return nil
}

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("Not enough or to many arguments")
	}
	if len(args) > 1 {
		return errors.New("Too many arguments")
	}
	pokemonName := args[0]
	_, ok := cfg.Pokedex[pokemonName]
	if ok {
		fmt.Printf("%s already in Pokedex\n", pokemonName)
		return nil
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", args[0])
	catchPokemon(pokemonName, cfg)
	return nil
}

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("Not enough or to many arguments")
	}
	if len(args) > 1 {
		return errors.New("Too many arguments")
	}
	pokemonName := args[0]
	_, ok := cfg.Pokedex[pokemonName]
	if !ok {
		fmt.Printf("you have not caught that pokemon\n")
	} else {
		fmt.Printf("Name: %s\n", cfg.Pokedex[pokemonName].Name)
		fmt.Printf("Height: %d\n", cfg.Pokedex[pokemonName].Height)
		fmt.Printf("Weight: %d\n", cfg.Pokedex[pokemonName].Weight)
		fmt.Printf("Stats:\n")
		for i := 0; i < len(cfg.Pokedex[pokemonName].Stats); i++ {
			fmt.Printf("  -%s: %d\n", cfg.Pokedex[pokemonName].Stats[i].Stat.Name, cfg.Pokedex[pokemonName].Stats[i].BaseStat)
		}
		fmt.Printf("Types:\n")
		for j := 0; j < len(cfg.Pokedex[pokemonName].Types); j++ {
			fmt.Printf("  -%s\n", cfg.Pokedex[pokemonName].Types[j].Type.Name)
		}
	}
	return nil
}

func commandPokedex(cfg *config, args ...string) error {
	if len(args) != 0 {
		return errors.New("Incorrect command usage")
	}
	if cfg.Pokedex == nil {
		fmt.Printf("You have not catched any pokemon")
		return nil
	}
	fmt.Printf("Your Pokedex:\n")
	for key := range cfg.Pokedex {
		fmt.Printf(" - %s\n", key)
	}
	return nil
}
