package models

// struct pour obtenir les deux information indépendemment pour les traiter
type AdaptedDateLoc struct {
	ID       int
	Location string
	Dates    []string
}
