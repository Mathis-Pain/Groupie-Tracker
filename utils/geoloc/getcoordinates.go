package geoloc

import "time"

func GetCoordinates(place string) Coordinates {
	// Récupère les coordonées GPS du lieu demandé
	result, valid := ExtractCoordinates(place)
	if !valid {
		return Coordinates{}
	}
	coordinates := ConvertCoordinates(result, place)
	time.Sleep(600 * time.Millisecond)
	return coordinates
}
