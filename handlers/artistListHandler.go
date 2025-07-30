package handlers

import (
	"groupie-tracker/utils"
	"html/template"
	"log"
	"net/http"
)

var artistListHmtl = template.Must(template.ParseFiles("templates/artistlist.html"))

func ArtistListHandler(w http.ResponseWriter, _ *http.Request) {
	data := struct {
		Artists []utils.Artist
	}{
		Artists: utils.FullArtistList,
	}
	//handlers.artistListHandler(w, r)
	err := artistListHmtl.Execute(w, data)
	if err != nil {
		log.Println("Non execution template")
		utils.InternalServError(w)
	}
}
