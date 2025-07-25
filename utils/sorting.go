package utils

import "sort"

// Fonction pour trier les groupes par date de création
func SortByCreationDate(artists []Artist, request int) []Artist {
	sort.Slice(artists, func(i, j int) bool {
		return artists[i].CreationDate < artists[j].CreationDate
	})

	return artists
}

// Fonction pour trier les groupes par ordre alphabétique
func SortAlpha(artists []Artist) []Artist {
	sort.Slice(artists, func(i, j int) bool {
		return artists[i].Name < artists[j].Name
	})

	return artists
}

// Fonction pour remettre le tri par défaut (par id)
func SortByID(artists []Artist) []Artist {
	sort.Slice(artists, func(i, j int) bool {
		return artists[i].ID < artists[j].ID
	})

	return artists
}
