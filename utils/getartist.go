package utils

import (
	"encoding/json"
)

type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
}

var FullArtistList = GetArtists()

func GetArtists() []Artist {
	jsonURL := "https://groupietrackers.herokuapp.com/api/artists"

	content := ReadJson(jsonURL)

	// Create slice structures Artist
	var sliceStructArtists []Artist

	// Add data of artist to sliceStructArtists
	err := json.Unmarshal(content, &sliceStructArtists)
	if err != nil {
		return nil
	}

	return sliceStructArtists
}
