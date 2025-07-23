package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
)

// struct pour récupérer les dates au lieu associé
type DatesLoc struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

// struct pour obtenir les deux information indépendemment pour les traiter
type AdaptedDateLoc struct {
	Location string
	Dates    []string
}

// fonction qui récupère les données pour un id donné
func GetDateLocations(id int) []AdaptedDateLoc {
	jsonURL := fmt.Sprint("https://groupietrackers.herokuapp.com/api/relation/", id)

	//HTTP GET request
	resp, err := http.Get(jsonURL) // Récupère les données du fichier json (ou renvoie une erreur)
	if err != nil {
		return nil
	}

	defer resp.Body.Close() // Libère la mémoire crée pour la lecture du fichier à la fin de la fonction

	// HTTP status code (200 OK).
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	//Lire la totalité du fichier
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	var DatesLocationBrut DatesLoc

	var adapted []AdaptedDateLoc

	//Récupérer les données et les stocker dans la struct
	err = json.Unmarshal(content, &DatesLocationBrut)
	if err != nil {
		fmt.Println("Erreur Unmarshal :", err)
		return nil
	}
	//Récupérer des données qui nous intéresse en parcourant les données brutes
	for location, dates := range DatesLocationBrut.DatesLocations {
		adapted = append(adapted, AdaptedDateLoc{
			Location: location,
			Dates:    dates,
		})
	}

	//S'assurer que les lieux sont triés par ordre alphabétique
	sort.Slice(adapted, func(i, j int) bool {
		return adapted[i].Location < adapted[j].Location
	})

	return adapted
}
