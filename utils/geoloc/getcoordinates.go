package geoloc

import (
	"groupie-tracker/models"
	"time"
)

func GetCoordinates(place string) models.Coordinates {
	// Récupère les coordonées GPS du lieu demandé
	result, valid := ExtractCoordinates(place)
	if !valid {
		return models.Coordinates{}
	}
	coordinates := ConvertCoordinates(result, place)
	time.Sleep(600 * time.Millisecond)
	return coordinates
}
