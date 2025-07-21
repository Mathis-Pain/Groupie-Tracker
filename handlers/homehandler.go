package handlers

import (
	"groupie-tracker/utils"
	"html/template"
	"log"
	"net/http"
)

var homehtml = template.Must(template.ParseFiles("templates/home.html"))

func HomeHandler(w http.ResponseWriter, _ *http.Request) {
	artists := utils.GetArtists()
	if artists == nil {
		return
	}
	data := struct {
		Artists []utils.Artist
	}{
		Artists: artists,
	}
	//handlers.HomeHandler(w, r)
	err := homehtml.Execute(w, data)
	if err != nil {
		log.Println("Non execution template")
		utils.InternalServError(w)
	}
}
