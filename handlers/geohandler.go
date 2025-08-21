package handlers

import (
	"encoding/json"
	"groupie-tracker/models"
	"groupie-tracker/utils/geoloc"
	"log"
	"net/http"
)

// Fonction pour gérer la création de la carte avec les lieux de concert en asynchrone
// La page "artiste" se charge seule, sans la carte, qui se construit en différé avec le code javascript de base + cette fonction
// Evite les gros ralentissements au chargement de chaque page artiste
type PlacesToMap struct {
	Locations []string `json:"locations"`
}

type FinalMapData struct {
	Coordinates []models.Coordinates `json:"Coordinates"`
}

func GeoHandler(w http.ResponseWriter, r *http.Request) {

	// Récupère la liste des lieux à localiser sur la map via les informations de la page
	var places PlacesToMap
	if err := json.NewDecoder(r.Body).Decode(&places); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Récupère les coordonnées pour chaque ville avec les fonctions de géolocalisation
	var coordinates []models.Coordinates
	for _, location := range places.Locations {
		coords := geoloc.GetCoordinates(location)
		coordinates = append(coordinates, coords)
	}

	// Renvoie toutes les coordonnées à la page pour que la carte s'affiche une fois toutes les villes chargées
	finalMap := FinalMapData{Coordinates: coordinates}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(finalMap); err != nil {
		log.Print("Erreur dans la récupération des coordonnées pour la carte", err)
	}

}
