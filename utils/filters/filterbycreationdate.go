package filters

import "groupie-tracker/utils"

// Filtre pour ne garder que les groupes dont la date de création se situe après la date demandée
func FilterByCreationDate(artists []utils.Artist, request [2]int) []utils.Artist {
	var filteredList []utils.Artist
	for _, current := range artists {
		if current.CreationDate >= request[0] && current.CreationDate <= request[1] {
			filteredList = append(filteredList, current)
		}
	}
	return filteredList
}
