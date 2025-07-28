package handlers

import (
	"fmt"
	"groupie-tracker/utils"
	"net/http"
	"strconv"
	"strings"
)

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	query := strings.ToLower(r.URL.Query().Get("query"))
	fmt.Print(query)
	artists := utils.GetArtists()
	for _, artist := range artists {
		if strings.ToLower(artist.Name) == query {
			// Redirection vers la page de l'artiste
			http.Redirect(w, r, fmt.Sprintf("/artist/%d", artist.ID), http.StatusSeeOther)
			return
		} else if strconv.Itoa(artist.CreationDate) == query {
			http.Redirect(w, r, fmt.Sprintf("/artist/%d", artist.ID), http.StatusSeeOther)
			return
		} else if strings.ToLower(artist.FirstAlbum) == query {
			// Redirection vers la page de l'artiste
			http.Redirect(w, r, fmt.Sprintf("/artist/%d", artist.ID), http.StatusSeeOther)
		}
	}
	utils.NotFoundHandler(w)
}
