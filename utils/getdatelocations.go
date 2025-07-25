package utils

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// struct pour récupérer les dates au lieu associé
type DatesLoc struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

// struct pour obtenir les deux information indépendemment pour les traiter
type AdaptedDateLoc struct {
	ID       int
	Location string
	Dates    []string
}

// fonction qui récupère les données pour un id donné
func GetDateLocations(id int) []AdaptedDateLoc {
	jsonURL := fmt.Sprint("https://groupietrackers.herokuapp.com/api/relation/", id)

	content := ReadJson(jsonURL)

	var DatesLocationBrut DatesLoc

	var adapted []AdaptedDateLoc

	//Récupérer les données et les stocker dans la struct
	err := json.Unmarshal(content, &DatesLocationBrut)
	if err != nil {
		fmt.Println("Erreur Unmarshal :", err)
		return nil
	}
	//Récupérer des données qui nous intéresse en parcourant les données brutes
	for location, dates := range DatesLocationBrut.DatesLocations {
		adapted = append(adapted, AdaptedDateLoc{
			ID:       DatesLocationBrut.ID,
			Location: FormatLocations(location),
			Dates:    dates,
		})
	}

	//S'assurer que les lieux sont triés par ordre alphabétique
	sort.Slice(adapted, func(i, j int) bool {
		return adapted[i].Location < adapted[j].Location
	})

	return adapted
}

// Fonction qui remplace les '_' par des espaces et les '-' par des ',' des noms de lieux
func FormatLocations(loc string) string {
	var format []rune
	var result []rune
	if loc == "" {
		return ""
	}

	for _, char := range loc {
		if char == '_' {
			format = append(format, ' ')
			continue
		}
		if char == '-' {
			format = append(format, ',')
			format = append(format, ' ')
			continue
		} else {
			format = append(format, char)
		}
	}

	words := strings.Split(string(format), " ")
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
