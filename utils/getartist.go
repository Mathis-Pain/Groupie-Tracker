package utils

import (
	"encoding/json"
	"groupie-tracker/models"
)

var FullArtistList = GetArtists()

func GetArtists() []models.Artist {
	jsonURL := "https://groupietrackers.herokuapp.com/api/artists"

	content := ReadJson(jsonURL)

	// Create slice structures Artist
	var sliceStructArtists []models.Artist

	// Add data of artist to sliceStructArtists
	err := json.Unmarshal(content, &sliceStructArtists)
	if err != nil {
		return nil
	}

	return sliceStructArtists
}
