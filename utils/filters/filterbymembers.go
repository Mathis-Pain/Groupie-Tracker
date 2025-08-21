package filters

import (
	"groupie-tracker/models"
)

// Fonction pour ne garder que les groupes ayant un certain nombre de membres (peut contenir plusieurs nombres)
func FilterByMembers(artists []models.Artist, request []int) []models.Artist {
	var filteredList []models.Artist

	for _, current := range artists {
		for i := 0; i < len(request); i++ {
			if len(current.Members) == request[i] || request[i] == 9 && len(current.Members) >= request[i] {
				filteredList = append(filteredList, current)
			}
		}
	}

	return filteredList
}
