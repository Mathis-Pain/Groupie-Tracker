package handlers

import (
	"encoding/json"
	"groupie-tracker/utils"
	"net/http"
	"strings"
)

func SuggestHandler(w http.ResponseWriter, r *http.Request) {
	query := strings.ToLower(r.URL.Query().Get("q"))

	var groups []map[string]string
	var members []map[string]string

	if query == "" {
		json.NewEncoder(w).Encode([]map[string]string{})
		return
	}

	for _, artist := range utils.FullArtistList {
		// Chercher dans le nom de l'artiste (groupes)
		if strings.Contains(strings.ToLower(artist.Name), query) {
			groups = append(groups, map[string]string{
				"name": artist.Name,
				"type": "artiste/groupe",
			})
		}

		// Chercher dans les membres
		for _, member := range artist.Members {
			if strings.Contains(strings.ToLower(member), query) {
				members = append(members, map[string]string{
					"name": member,
					"type": "membre",
				})
			}
		}
	}

	// On concatène les groupes en premier, puis les membres
	results := append(groups, members...)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
