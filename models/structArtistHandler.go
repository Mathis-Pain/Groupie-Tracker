package models

type DataArtistHandler struct {
	DatesLoc  []AdaptedDateLoc
	Artist    Artist
	Video     string
	Key       string
	Locations []string // Liste des villes dans une slice à part pour le chargement différé de la carte
}
