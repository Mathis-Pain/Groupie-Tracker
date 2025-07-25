package utils

import "sort"

// Fonction pour trier les groupes par date de création
func SortByCreationDate(artists []Artist, request int, order bool) []Artist {
	sort.Slice(artists, func(i, j int) bool {
		// Tri par ordre croissant ou décroissant selon "order" (true = croissant, false = décroissant)
		if order {
			return artists[i].CreationDate < artists[j].CreationDate
		} else {
			return artists[i].CreationDate > artists[j].CreationDate
		}
	})

	return artists
}

// Fonction pour trier les groupes par ordre alphabétique
func SortAlpha(artists []Artist, order bool) []Artist {
	sort.Slice(artists, func(i, j int) bool {
		// Tri par ordre croissant ou décroissant selon "order" (true = croissant, false = décroissant)
		if order {
			return artists[i].Name < artists[j].Name
		} else {
			return artists[i].Name > artists[j].Name
		}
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
