package filters

import (
	"groupie-tracker/models"
)

// Filtre pour ne garder que les groupes dont la date de création se situe après la date demandée
func FilterByCreationDate(artists []models.Artist, request [2]int) []models.Artist {
	var filteredList []models.Artist
	for _, current := range artists {
		if current.CreationDate >= request[0] && current.CreationDate <= request[1] {
			filteredList = append(filteredList, current)
		}
	}
	return filteredList
}
