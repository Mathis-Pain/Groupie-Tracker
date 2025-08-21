package handlers

import (
	"groupie-tracker/models"
	"groupie-tracker/utils"
	"groupie-tracker/utils/filters"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

var NotFoundSearchRequest = template.Must(template.ParseFiles("templates/notfoundsearchrequest.html"))

func SearchHandler(w http.ResponseWriter, r *http.Request) {
	// Récupère ce qu'il y a dans l'url apres "query"
	query := strings.ToLower(r.URL.Query().Get("query"))
	if len(query) > 100 {
		utils.StatusBadRequest(w)
		return
	}
	// Recherche de concordance entre le query et les lieux de concert
	locations := filters.FilterByLocations(utils.FullArtistList, query)
	if utils.FullArtistList == nil {
		return
	}

	var filteredArtists []models.Artist
	// Recherche de concordance entre le query et la liste d’information disponible sur les groupes/artistes
	for _, artist := range utils.FullArtistList {
		if strings.Contains(strings.ToLower(artist.Name), query) {
			filteredArtists = append(filteredArtists, artist)
		} else if strings.Contains(strings.ToLower(artist.FirstAlbum), query) {
			filteredArtists = append(filteredArtists, artist)
		} else if strconv.Itoa(artist.CreationDate) == query {
			filteredArtists = append(filteredArtists, artist)
		} else {
			for _, member := range artist.Members {
				if strings.Contains(strings.ToLower(member), query) {
					filteredArtists = append(filteredArtists, artist)
					break
				}
			}
		}
	}
	if len(filteredArtists) == 0 {
		filteredArtists = locations
	}

	if len(filteredArtists) == 0 {
		err := NotFoundSearchRequest.Execute(w, r)
		if err != nil {
			log.Println("Non execution template")
			utils.InternalServError(w)
		}
	}

	if len(filteredArtists) == 1 {
		artistID := filteredArtists[0].ID
		http.Redirect(w, r, "/artist/"+strconv.Itoa(artistID), http.StatusSeeOther)
		return
	}

	// on crée la structure qui contient tous les résultats trouvés
	data := struct {
		Artists []models.Artist
	}{
		Artists: filteredArtists,
	}
	// on l'execute dans artistListHtml
	err := artistListHmtl.Execute(w, data)
	if err != nil {
		log.Println("Non execution template")
		utils.InternalServError(w)
	}
}
