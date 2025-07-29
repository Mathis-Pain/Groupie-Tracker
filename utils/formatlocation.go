package utils

import (
	"strings"
	"unicode"
)

// Fonction qui remplace les '_' par des espaces et les '-' par des ',' des noms de lieux
func FormatLocations(loc string) string {
	var result []rune
	if loc == "" {
		return ""
	}

	loc = strings.ReplaceAll(loc, "_", " ")
	loc = strings.ReplaceAll(loc, "-", ", ")

	words := strings.Split(string(loc), " ")
	for j, word := range words {
		for i, char := range word {
			if j == len(words)-1 {
				result = append(result, unicode.ToUpper(char))
				continue
			}
			if i == 0 {
				result = append(result, unicode.ToUpper(char))
				continue
			}
			result = append(result, char)
		}
		result = append(result, ' ')
	}

	return string(result)
}
