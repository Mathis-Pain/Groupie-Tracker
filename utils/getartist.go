package utils

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
)

type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
}

func GetVideo(id int) string {
	jsonFile, err := os.Open("./static/videos.json")
	if err != nil {
		return "Error opening file"
	}

	defer jsonFile.Close()

	content, err := io.ReadAll(jsonFile)
	if err != nil {
		return "Error reading file"
	}

	type video struct {
		ID   int    `json:"id"`
		Link string `json:"video"`
	}

	var videolink video
	var allvideos []video

	err = json.Unmarshal(content, &allvideos)
	if err != nil {
		return "Error creating structure"
	}

	videolink = allvideos[id-1]
	return videolink.Link
}

func GetArtists() []Artist {
	jsonURL := "https://groupietrackers.herokuapp.com/api/artists"

	// HTTP GET request
	resp, err := http.Get(jsonURL) // Récupère les données du fichier json (ou renvoie une erreur)
	if err != nil {
		return nil
	}
	defer resp.Body.Close() // Libère la mémoire crée pour la lecture du fichier à la fin de la fonction

	// HTTP status code (200 OK).
	if resp.StatusCode != http.StatusOK {
		return nil
	}

	// Lis les données récupérées
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	// Crée une slice de structures Artist
	var sliceStructArtists []Artist

	// Replis chaque structure de la slice avec les données de l'artiste correspondant
	err = json.Unmarshal(content, &sliceStructArtists)
	if err != nil {
		return nil
	}

	return sliceStructArtists
}
