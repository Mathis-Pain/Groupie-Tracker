package filters

import "groupie-tracker/utils"

// Fonction pour ne garder que les groupes ayant un certain nombre de membres (peut contenir plusieurs nombres)
func FilterByMembers(artists []utils.Artist, request []int) []utils.Artist {
	var filteredList []utils.Artist

	for _, current := range artists {
		for i := 0; i < len(request); i++ {
			if len(current.Members) == request[i] || request[i] == 9 && len(current.Members) >= request[i] {
				filteredList = append(filteredList, current)
			}
		}
	}

	return filteredList
}
