package handlers

import (
	"groupie-tracker/utils"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

var artistHtml = template.Must(template.ParseFiles("templates/artist.html"))

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	//Créations des variables pour l'url
	var path string
	var parts []string
	var artists []utils.Artist

	// Variable pour les processus asynchrones
	var wg sync.WaitGroup

	// Lance en parallèle l'analyse de l'url et la construction de la liste des artistes
	wg.Add(2)
	go func() {
		defer wg.Done()
		path = strings.Trim(r.URL.Path, "/") // retire les "/" au début/fin
		parts = strings.Split(path, "/")
		// Vérification de la validité de l'url
		if len(parts) != 2 || parts[0] != "artist" {
			http.NotFound(w, r)
			return
		}
	}()
	go func() {
		defer wg.Done()
		artists = utils.GetArtists()
	}()
	wg.Wait()

	// Vérifie que l'artiste existe dans la liste ou que l'ID est valide
	id, err := strconv.Atoi(parts[1])
	if err != nil || id < 1 {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	} else if id > len(artists) {
		http.Error(w, "Artist not found", http.StatusNotFound)
		return
	}

	// Création des variables pour extraire les informations de la page HTML
	var datesLoc []utils.AdaptedDateLoc
	var artist utils.Artist
	var video string

	// Lance en parallèle la création de la liste des dates de concert, la récupération de l'artiste à afficher et l'url de la vidéo
	wg.Add(3)
	go func() {
		defer wg.Done()
		datesLoc = utils.GetDateLocations(id)
	}()
	go func() {
		defer wg.Done()
		artist = artists[id-1]
	}()
	go func() {
		defer wg.Done()
		video = utils.GetVideo(id)
	}()
	wg.Wait()

	// Création de la structure à envoyer à la page html pour afficher les informations de l'artiste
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
