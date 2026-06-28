package game

import "strings"

type command struct {
	first  string
	second string
}

func parseCommand(input string) command {
	words := strings.Fields(input)
	var result command
	if len(words) > 0 {
		result.first = a5(words[0])
	}
	if len(words) > 1 {
		result.second = a5(words[1])
	}
	return result
}

func a5(word string) string {
	if len(word) > 5 {
		word = word[:5]
	}
	return word
}
