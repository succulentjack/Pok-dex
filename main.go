package main

import (
	"bufio"
	"fmt"
	"os"
	"pokedexcli/internal/pokecache"
	"strings"
	"time"
)

func main() {
	commands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Display help info",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Dispalys the name of 20 location areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the name of previous 20 location areas in the Pokemon world",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Displays the names of pokemons found in location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catching a Pokemon and adding them to user's pokedex",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "View detailed information about pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "View all cached pokemons",
			callback:    commandPokedex,
		},
	}
	cfg := config{}
	cfg.Pokedex = make(map[string]Pokemon)
	cfg.Cache = pokecache.NewCache(5 * time.Second)

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}
		commandName := strings.ToLower(words[0])
		args := words[1:]

		comm, ok := commands[commandName]
		if !ok {
			fmt.Print("Unknown command\n")
			continue
		}
		err := comm.callback(&cfg, args...)
		if err != nil {
			fmt.Println(err)
		}
	}
}
