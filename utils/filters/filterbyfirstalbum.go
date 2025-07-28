package filters

import (
	"groupie-tracker/utils"
	"strconv"
)

// Filtre pour ne garder que les groupes dont le premier album date d'après la date demandée (par année)
func FilterByFirstAlbum(artists []utils.Artist, request int) []utils.Artist {

	var IDlist []int
	var filteredList []utils.Artist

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
