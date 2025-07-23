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
	// Get data of json file (or return error)
	resp, err := http.Get(jsonURL)
	if err != nil {
		return nil
	}
	// close to free memory at the end of the function
	defer resp.Body.Close()

	// HTTP status code (200 OK).
	if resp.StatusCode != http.StatusOK {
		return nil
	}

	// Read file of get json
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	// Create slice structures Artist
	var sliceStructArtists []Artist

	// Add data of artist to sliceStructArtists
	err = json.Unmarshal(content, &sliceStructArtists)
	if err != nil {
		return nil
	}

	return sliceStructArtists
}
