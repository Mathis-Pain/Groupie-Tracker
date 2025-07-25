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

	var IDlist []int
	var filteredList []Artist

	for _, current := range artists {
		var IDtoSave int
		var year int
		// Récupère l'année de sortie du premier album au format int
		for i := 6; i < 10; i++ {
			n, _ := strconv.Atoi(string(current.FirstAlbum[i]))
			year += n
			if i != 9 {
				year *= 10
			}
		}
		// Si l'année est comprise dans la requête, ajoute l'ID à la liste des artistes valides
		if year >= request {
			IDtoSave = current.ID
			IDlist = append(IDlist, IDtoSave)
		}
		year = 0
	}

	// Ajoute l'artiste à la struct finale si son ID est présent dans la liste
	for _, current := range artists {
		for i := 0; i < len(IDlist); i++ {
			if current.ID == IDlist[i] {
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

type CityAndStates struct {
	State  string
	Cities []string
}

// Fonction pour ne garder que les groupes ayant des concerts dans l'une des villes, pays ou états (USA, Canada, Australie) demandées
func FilterByLocations(artists []Artist, request []string) []Artist {
	citystate := CityAndState()

	// Récupère la liste des lieux de concert pour chaque artiste
	var locations []AdaptedDateLoc
	for i := 0; i < len(artists); i++ {
		locations = append(locations, GetDateLocations(artists[i].ID)...)
	}

	// Ajoute le nom de l'état à la suite du nom de la ville pour qu'il soit possible de trouver les concerts d'une ville en cherchant le nom de l'état (exemple Los Angeles, Californie)
	for k := 0; k < len(locations); k++ {
		for i := 0; i < len(citystate); i++ {
			for j := 0; j < len(citystate[i].Cities); j++ {
				if strings.Contains(locations[k].Location, citystate[i].Cities[j]) {
					locations[k].Location = locations[k].Location + ", " + citystate[i].State
				}
			}
		}
	}

	// Met la requête et la liste des viles entièrement en minuscules pour éviter les erreurs dans la recherche
	for i := 0; i < len(request); i++ {
		for _, s := range request[i] {
			s = unicode.ToLower(s)
		}
	}

	for i := 0; i < len(locations); i++ {
		for _, s := range locations[i].Location {
			s = unicode.ToLower(s)
		}
	}

	var filteredList []Artist

	// Vérifie pour chaque artiste s'il donne un concert dans l'un des lieu demandé
	// Deux boucles car les emplacements de concerts ne sont pas enregistrés dans la même struct que les informations des artistes et qu'on a besoin des deux ID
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

// Crée une structure pour ranger les villes par état et par pays (pour le fonctionnement interne de FilterByLocations)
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
