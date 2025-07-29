package handlers

import (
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
	allArtists := utils.GetArtists()
	locations := filters.FilterByLocations(allArtists, query)
	if allArtists == nil {
		return
	}

	var filteredArtists []utils.Artist
	// Ajoute les artistes en fonction de ce qui est trouvé dans la searchbarre
	for _, artist := range allArtists {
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

	data := struct {
		Artists []utils.Artist
	}{
		Artists: filteredArtists,
	}

	err := artistListHmtl.Execute(w, data)
	if err != nil {
		log.Println("Non execution template")
		utils.InternalServError(w)
	}

}
