package handlers

import (
	"groupie-tracker/utils"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

var artistHtml = template.Must(template.ParseFiles("templates/artist.html"))

func ArtistHandler(w http.ResponseWriter, r *http.Request) {

	path := strings.Trim(r.URL.Path, "/") // retire les "/" au début/fin
	parts := strings.Split(path, "/")
	// on verifie que l'url sois bon
	if len(parts) != 2 || parts[0] != "artist" {
		http.NotFound(w, r)
		return
	}
	log.Print(parts[1])

	id, err := strconv.Atoi(parts[1])
	if err != nil || id < 1 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	artists := utils.GetArtists()
	if id > len(artists) {
		http.Error(w, "Artist not found", http.StatusNotFound)
		return
	}

	datesLoc := utils.GetDateLocations(id)
	artist := artists[id-1]
	video := utils.GetVideo(id)

	data := struct {
		DatesLoc []utils.AdaptedDateLoc
		Artist   utils.Artist
		Video    string
	}{
		DatesLoc: datesLoc,
		Artist:   artist,
		Video:    video,
	}

	err = artistHtml.Execute(w, data)
	if err != nil {
		//http.Error(w, "Template error", http.StatusInternalServerError)
		log.Print("template error :", err)
	}
}
