package filters

import (
	"groupie-tracker/utils"
	"strings"
	"sync"
	"unicode"
)

// Fonction pour ne garder que les groupes ayant des concerts dans l'une des villes, pays ou états (USA, Canada, Australie) demandés
func FilterByLocations(artists []utils.Artist, request []string) []utils.Artist {
	citystate := CityAndState()

	// Récupère la liste des lieux de concert pour chaque artiste
	var locations []utils.AdaptedDateLoc
	for i := 0; i < len(artists); i++ {
		locations = append(locations, utils.GetDateLocations(artists[i].ID)...)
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

	var wg sync.WaitGroup
	wg.Add(2)
	// Met la requête et la liste des villes entièrement en minuscules pour éviter les erreurs dans la recherche
	go func() {
		for i := 0; i < len(request); i++ {
			for _, s := range request[i] {
				s = unicode.ToLower(s)
			}
		}
	}()
	go func() {
		for i := 0; i < len(locations); i++ {
			for _, s := range locations[i].Location {
				s = unicode.ToLower(s)
			}
		}
	}()
	wg.Wait()

	var filteredList []utils.Artist

	// Vérifie pour chaque artiste s'il donne un concert dans l'un des lieux demandés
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
