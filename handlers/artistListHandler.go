package handlers

import (
	"groupie-tracker/utils"
	"html/template"
	"log"
	"net/http"
)

var artistListHmtl = template.Must(template.ParseFiles("templates/artistList.html"))

func ArtistListHandler(w http.ResponseWriter, _ *http.Request) {
	artists := utils.GetArtists()
	if artists == nil {
		return
	}
	data := struct {
		Artists []utils.Artist
	}{
		Artists: artists,
	}
	//handlers.artistListHandler(w, r)
	err := artistListHmtl.Execute(w, data)
	if err != nil {
		log.Println("Non execution template")
		utils.InternalServError(w)
	}
}
