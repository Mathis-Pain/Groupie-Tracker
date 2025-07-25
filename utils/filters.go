package utils

import (
	"encoding/json"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"
)

// Fonctions de filtrage : date de création, date de premier album, nombre de membres, lieux de concert

// Filtre pour ne garder que les groupes dont la date de création se situe après la date demandée
func FilterByCreationDate(artists []Artist, request int) []Artist {
	var filteredList []Artist
	for _, current := range artists {
		if current.CreationDate >= request {
			filteredList = append(filteredList, current)
		}
	}
	return filteredList
}

// Filtre pour ne garder que les groupes dont le premier album date d'après la date demandée (par année)
func FilterByFirstAlbum(artists []Artist, request int) []Artist {
	type DateFilter struct {
		ID        int
		AlbumYear int
	}

	var yearList []DateFilter
	var filteredList []Artist
	for _, current := range artists {
		var yearInt DateFilter
		var year int
		for i := 6; i < 10; i++ {
			n, _ := strconv.Atoi(string(current.FirstAlbum[i]))
			year += n
			if i != 9 {
				year *= 10
			}
		}
		if year >= request {
			yearInt.ID = current.ID
			yearInt.AlbumYear = year
			yearList = append(yearList, yearInt)
		}
		year = 0
	}

	for _, current := range artists {
		for i := 0; i < len(yearList); i++ {
			if current.ID == yearList[i].ID {
				filteredList = append(filteredList, current)
				break
			}
		}
	}

	return filteredList
}

type CityAndStates struct {
	State  string
	Cities []string
}

// Fonction pour ne garder que les groupes ayant un certain nombre de membres (peut contenir plusieurs nombres)
func FilterByMembers(artists []Artist, request []int) []Artist {
	var filteredList []Artist

	for _, current := range artists {
		for i := 0; i < len(request); i++ {
			if len(current.Members) == request[i] {
				filteredList = append(filteredList, current)
			}
		}
	}

	return filteredList
}

// Fonction pour ne garder que les groupes ayant des concerts dans l'une des villes, pays ou états (USA, Canada, Australie) demandées
func FilterByLocations(artists []Artist, request []string) []Artist {
	citystate := CityAndState()

	for i := 0; i < len(request); i++ {
		for index, s := range request[i] {
			if index == 0 {
				s = unicode.ToUpper(s)
			} else {
				s = unicode.ToLower(s)
			}
		}
	}

	var locations []AdaptedDateLoc

	for i := 0; i < len(artists); i++ {
		locations = append(locations, GetDateLocations(artists[i].ID)...)
	}

	for k := 0; k < len(locations); k++ {
		for i := 0; i < len(citystate); i++ {
			for j := 0; j < len(citystate[i].Cities); j++ {
				if strings.Contains(locations[k].Location, citystate[i].Cities[j]) {
					locations[k].Location = locations[k].Location + ", " + citystate[i].State
				}
			}
		}
	}

	var filteredList []Artist

	for _, current := range artists {
		for _, places := range locations {
			for i := 0; i < len(request); i++ {
				if current.ID == places.ID && strings.Contains(places.Location, request[i]) {
					filteredList = append(filteredList, current)
				}
			}
		}
	}

	return filteredList
}

func CityAndState() []CityAndStates {
	jsonFile, err := os.Open("./static/statescities.json")
	if err != nil {
		return nil
	}

	defer jsonFile.Close()

	content, err := io.ReadAll(jsonFile)
	if err != nil {
		return nil
	}

	var cityandstate []CityAndStates

	err = json.Unmarshal(content, &cityandstate)
	if err != nil {
		return nil
	}

	return cityandstate
}
