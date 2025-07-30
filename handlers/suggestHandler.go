package handlers

import (
	"groupie-tracker/utils"
	"net/http"
	"strings"
)

func SuggestHandler(w http.ResponseWriter, r *http.Request) {
	query := strings.ToLower(r.URL.Query().Get("q"))

	if len(query) > 100 {
		http.Error(w, "Recherche trop longue", http.StatusBadRequest)
		return
	}

	// Si pas de texte → on renvoie rien
	if query == "" {
		w.Write([]byte(""))
		return
	}

	var html string

	for _, artist := range utils.FullArtistList {
		// Groupes
		if strings.Contains(strings.ToLower(artist.Name), query) {
			html += `<div class="suggestion-item"><strong>` + artist.Name + `</strong> <span class="type-label">– artiste/groupe</span></div>`
		}
		// Membres
		for _, member := range artist.Members {
			if strings.Contains(strings.ToLower(member), query) {
				html += `<div class="suggestion-item"><strong>` + member + `</strong> <span class="type-label">– membre</span></div>`
			}
		}
	}

	// On renvoie du HTML brut
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}
