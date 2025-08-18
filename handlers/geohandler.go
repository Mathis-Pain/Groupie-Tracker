package handlers

import (
	"groupie-tracker/utils"
	"net/http"
)

type PlacesToMap struct {
	Locations []string `json:"locations"`
}

type FinalMapData struct {
	Coordinates []utils.Coordinates `json:"coordinates"`
}

func GeoHandler(w http.ResponseWriter, r *http.Request) {
	var coordinates []utils.Coordinates

}
