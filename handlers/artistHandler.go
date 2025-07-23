package handlers

import (
	"groupie-tracker/utils"
	"html/template"
	"net/http"
	"strconv"
	"strings"
)

var artistHtml = template.Must(template.ParseFiles("templates/artist.html"))

func ArtistHandler(w http.ResponseWriter, _ *http.Request) {
	artist := utils.GetArtists()
	datesloc := utils.GetDateLocations()

	data := struct {
		Artist   []utils.Artist
		Datesloc utils.Wrapper
	}{
		Artist:   artist,
		Datesloc: datesloc,
	}

	err := artistHtml.Execute(w, data)
func ArtistHandler(w http.ResponseWriter, r *http.Request) {

	path := strings.Trim(r.URL.Path, "/") // retire les "/" au début/fin
	parts := strings.Split(path, "/")
	// on verifie que l'url sois bon
	if len(parts) != 2 || parts[0] != "artist" {
		http.NotFound(w, r)
		return
	}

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

	artist := artists[id-1]

	err = artistHtml.Execute(w, artist)
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
	}
}
