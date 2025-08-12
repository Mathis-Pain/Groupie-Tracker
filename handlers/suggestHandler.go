package handlers

import (
	"groupie-tracker/utils"
	"net/http"
	"strconv"
	"strings"
)

func SuggestHandler(w http.ResponseWriter, r *http.Request) {
	// Récupère ce qu'il y a dans l'url apres "q"
	query := strings.ToLower(r.URL.Query().Get("q"))

	if len(query) > 100 {
		http.Error(w, "Recherche trop longue", http.StatusBadRequest)
		return
	}

	if query == "" {
		w.Write([]byte(""))
		return
	}

	var html string

	// Map globale pour éviter les doublons sur toutes les villes
	seenLocations := make(map[string]bool)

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

		// Album
		if strings.Contains(strings.ToLower(artist.FirstAlbum), query) {
			html += `<div class="suggestion-item"><strong>` + artist.FirstAlbum + `</strong> <span class="type-label">– First album</span></div>`
		}

		// Année de création
		if strings.Contains(strconv.Itoa(artist.CreationDate), query) {
			html += `<div class="suggestion-item"><strong>` + strconv.Itoa(artist.CreationDate) + `</strong> <span class="type-label">– Creation date</span></div>`
		}

		// Lieux
		locations := utils.GetDateLocations(artist.ID, 1)
		for _, location := range locations {
			locNormalized := strings.TrimSpace(strings.ToLower(location.Location))
			if strings.Contains(locNormalized, query) && !seenLocations[locNormalized] {
				html += `<div class="suggestion-item"><strong>` + location.Location + `</strong> <span class="type-label">– Location</span></div>`
				seenLocations[locNormalized] = true
			}
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}
