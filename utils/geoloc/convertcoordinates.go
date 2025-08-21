package geoloc

import (
	"log"
	"strconv"
	"strings"
)

type Coordinates struct {
	Latitude  float64
	Longitude float64
	Icon      string
	Name      string
}

func ConvertCoordinates(result LatLong, place string) Coordinates {
	var converted Coordinates
	lat, err := strconv.ParseFloat(result.Latitude, 64)
	if err != nil {
		log.Print("error converting latitude.")
		return Coordinates{}
	}
	lon, err2 := strconv.ParseFloat(result.Longitude, 64)
	if err2 != nil {
		log.Print("error converting longitude.")
		return Coordinates{}
	}

	converted.Latitude = lat
	converted.Longitude = lon
	converted.Icon = result.Icon
	// Récupération du nom de la ville seulement (sans le pays, l'état, etc)
	parts := strings.Split(place, ",")
	converted.Name = parts[0]

	return converted
}
