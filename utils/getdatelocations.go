package utils

import (
	"encoding/json"
	"fmt"
	"groupie-tracker/models"
	"sort"
)

// fonction qui récupère les données pour un id donné
func GetDateLocations(id int) []models.AdaptedDateLoc {
	jsonURL := fmt.Sprint("https://groupietrackers.herokuapp.com/api/relation/", id)
	content := ReadJson(jsonURL)
	var DatesLocationBrut models.DatesLoc
	var adapted []models.AdaptedDateLoc

	//Récupérer les données et les stocker dans la struct
	err := json.Unmarshal(content, &DatesLocationBrut)
	if err != nil {
		fmt.Println("Erreur Unmarshal :", err)
		return nil
	}
	//Récupérer des données qui nous intéresse en parcourant les données brutes
	for location, dates := range DatesLocationBrut.DatesLocations {

		adapted = append(adapted, models.AdaptedDateLoc{
			ID:       DatesLocationBrut.ID,
			Location: FormatLocations(location),
			Dates:    dates,
		})

	}
	//S'assurer que les lieux sont triés par ordre alphabétique
	sort.Slice(adapted, func(i, j int) bool {
		return adapted[i].Location < adapted[j].Location
	})

	return adapted
}
