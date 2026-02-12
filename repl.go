package main

import "strings"

func cleanInput(text string) []string {
	var words []string
	words = strings.Fields(text)
	for i := 0; i < len(words); i++ {
		words[i] = strings.ToLower(words[i])
	}
	return words
}
