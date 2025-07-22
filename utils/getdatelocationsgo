package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type DateLoc struct {
	ID            int                 `json:"id"`
	DatesLocation map[string][]string `json:"datesLocations"`
}

type Wrapper struct {
	Index []DateLoc `json:"index"`
}

func GetDateLocations() Wrapper {
	jsonURL := "https://groupietrackers.herokuapp.com/api/relation"

	//HTTP GET request
	resp, err := http.Get(jsonURL) // Récupère les données du fichier json (ou renvoie une erreur)
	if err != nil {
		return Wrapper{}
	}

	defer resp.Body.Close() // Libère la mémoire crée pour la lecture du fichier à la fin de la fonction

	// HTTP status code (200 OK).
	if resp.StatusCode != http.StatusOK {
		return Wrapper{}
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return Wrapper{}
	}

	var wrapper Wrapper

	// Replis chaque structure de la slice avec les données de l'artiste correspondant
	err = json.Unmarshal(content, &wrapper)
	if err != nil {
		fmt.Println("Erreur Unmarshal :", err)
		return Wrapper{}
	}

	return wrapper

}
