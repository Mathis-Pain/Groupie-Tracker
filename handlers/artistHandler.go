package handlers

import (
	"groupie-tracker/utils"
	"html/template"
	"log"
	"net/http"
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
	if err != nil {
		log.Printf("Erreur lors de l'exécution du template artistHtml: %v", err)
		utils.NotFoundHandler(w)
	}
}
