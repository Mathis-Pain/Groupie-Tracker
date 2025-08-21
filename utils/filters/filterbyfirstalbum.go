package filters

import (
	"groupie-tracker/models"
	"log"
	"strconv"
	"strings"
)

// Filtre pour ne garder que les groupes dont le premier album date d'après la date demandée (par année)
func FilterByFirstAlbum(artists []models.Artist, request [2]int) []models.Artist {

	var filteredList []models.Artist

	for _, current := range artists {
		// Récupère l'année de sortie du premier album au format int
		parts := strings.Split(current.FirstAlbum, "-")
		if len(parts) != 3 {
			log.Print("Error getting first album date for artist ID ", current.ID)
			continue
		}
		year, err := strconv.Atoi(parts[2])
		if err != nil {
			log.Print("Error getting first album date for artist ID ", current.ID)
			continue
		}
		// Si l'année est comprise dans la requête, ajoute l'artiste à la liste
		if year >= request[0] && year <= request[1] {
			filteredList = append(filteredList, current)
		}
	}

	return filteredList
}
