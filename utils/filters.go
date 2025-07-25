package utils

import (
	"strconv"
	"strings"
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

// Fonction pour ne garder que les groupes ayant des concerts dans l'une des villes demandées (peut contenir plusieurs villes)
func FilterByLocations(artists []Artist, request []string) []Artist {
	var filteredList []Artist
	var locations []AdaptedDateLoc

	for i := 0; i < len(artists); i++ {
		locations = append(locations, GetDateLocations(artists[i].ID)...)
	}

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
