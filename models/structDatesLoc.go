package models

// struct pour récupérer les dates au lieu associé
type DatesLoc struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}
