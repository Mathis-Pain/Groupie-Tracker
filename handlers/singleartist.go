// Création des pages individuelles pour chaque artiste ou groupe
package handlers

import (
	"fmt"
	"groupie-tracker/utils"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
}

func singleArtist(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")

	if pathParts[1] == "artist" && pathParts[2] == "" {
		utils.NotFoundHandler(w, r)
	}

	artistID, err := strconv.Atoi(pathParts[2])

	if err != nil {
		utils.InternalServError(w)
	}

	url := fmt.Sprintf("https://groupietrackers.herokuapp.com/api/artists/ %v", artistID)
	artists := getArtists(url)
	if artists == nil {
		utils.InternalServError(w)
	}

	tmpl := template.Must(template.ParseFiles("templates/artist.html"))

	data := struct {
		Artists Artist
	}{
		Artists: artists[0],
	}
	//handlers.HomeHandler(w, r)
	err = tmpl.Execute(w, data)
	if err != nil {
		log.Println("Non execution template")
		utils.InternalServError(w)

	}
}
