package utils

import (
	"encoding/json"
	"io"
	"os"
)

type video struct {
	ID   int    `json:"id"`
	Link string `json:"video"`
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

	var videolink video
	var allvideos []video

	err = json.Unmarshal(content, &allvideos)
	if err != nil {
		return "Error creating structure"
	}

	videolink = allvideos[id-1]
	return videolink.Link
}
