package utils

import (
	"encoding/json"
	"fmt"
	"sort"
)

// struct pour récupérer les dates au lieu associé
type DatesLoc struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

// struct pour obtenir les deux information indépendemment pour les traiter
type AdaptedDateLoc struct {
	ID          int
	Location    string
	Dates       []string
	Coordinates Coordinates
}

// fonction qui récupère les données pour un id donné
func GetDateLocations(id int, mode int) []AdaptedDateLoc {
	jsonURL := fmt.Sprint("https://groupietrackers.herokuapp.com/api/relation/", id)
	content := ReadJson(jsonURL)
	var DatesLocationBrut DatesLoc
	var adapted []AdaptedDateLoc

	//Récupérer les données et les stocker dans la struct
	err := json.Unmarshal(content, &DatesLocationBrut)
	if err != nil {
		fmt.Println("Erreur Unmarshal :", err)
		return nil
	}
	//Récupérer des données qui nous intéresse en parcourant les données brutes
	for location, dates := range DatesLocationBrut.DatesLocations {
		if mode == 0 {
			adapted = append(adapted, AdaptedDateLoc{
				ID:          DatesLocationBrut.ID,
				Location:    FormatLocations(location),
				Dates:       dates,
				Coordinates: GetCoordinates(location),
			})
		} else {
			adapted = append(adapted, AdaptedDateLoc{
				ID:          DatesLocationBrut.ID,
				Location:    FormatLocations(location),
				Dates:       dates,
				Coordinates: Coordinates{},
			})
		}
	}
	//S'assurer que les lieux sont triés par ordre alphabétique
	sort.Slice(adapted, func(i, j int) bool {
		return adapted[i].Location < adapted[j].Location
	})

	return adapted
}
