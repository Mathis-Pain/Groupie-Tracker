package handlers

import (
	"groupie-tracker/models"
	"groupie-tracker/utils"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)

var artistHtml = template.Must(template.ParseFiles("templates/artist.html"))

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	// retire les "/" au début/fin
	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")

	// Vérification de la validité de l'URL AVANT de lancer des goroutines
	if len(parts) != 2 || parts[0] != "artist" {
		utils.NotFoundHandler(w)
		return
	}

	// Récupération de l'ID
	id, err := strconv.Atoi(parts[1])
	if err != nil || id < 1 {
		utils.NotFoundHandler(w)
		return
	}

	// Chargement des artistes
	artists := utils.FullArtistList

	// Vérifie que l'artiste existe
	if id > len(artists) {
		err := NotFoundSearchRequest.Execute(w, r)
		if err != nil {
			log.Println("Non execution template")
			utils.InternalServError(w)
		}
		return
	}

	// Variables pour les goroutines
	var (
		wg        sync.WaitGroup
		datesLoc  []models.AdaptedDateLoc
		artist    models.Artist
		video     string
		locations []string
	)

	// Lancer les traitements en parallèle
	wg.Add(3)
	go func() {
		defer wg.Done()
		datesLoc = utils.GetDateLocations(id)

		for _, concert := range datesLoc {
			current := strings.ReplaceAll(concert.Location, ", ", ",")
			locations = append(locations, current)
		}
	}()
	go func() {
		defer wg.Done()
		artist = utils.FullArtistList[id-1]
	}()
	go func() {
		defer wg.Done()
		video = utils.GetVideo(id)
	}()
	wg.Wait()

	// Données pour le template
	data := models.DataArtistHandler{
		DatesLoc:  datesLoc,
		Artist:    artist,
		Video:     video,
		Key:       os.Getenv("APIKey"),
		Locations: locations,
	}

	// Affichage
	if err := artistHtml.Execute(w, data); err != nil {
		utils.InternalServError(w)
		log.Print("template error :", err)
	}
}
