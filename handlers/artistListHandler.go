package handlers

import (
	"groupie-tracker/models"
	"groupie-tracker/utils"
	"html/template"
	"log"
	"net/http"
)

var artistListHmtl = template.Must(template.ParseFiles("templates/artistlist.html"))

// crée l'affichage de la liste complète d'artiste disponible
func ArtistListHandler(w http.ResponseWriter, _ *http.Request) {
	data := struct {
		Artists []models.Artist
	}{
		Artists: utils.FullArtistList,
	}

	err := artistListHmtl.Execute(w, data)
	if err != nil {
		log.Println("Non execution template")
		utils.InternalServError(w)
	}
}
