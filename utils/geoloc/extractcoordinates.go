package geoloc

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
)

type LatLong struct {
	Latitude  string `json:"lat"` // Latitude string
	Longitude string `json:"lon"` // Longitude string
	Icon      string `json:"icon"`
}

func ExtractCoordinates(place string) (LatLong, bool) {
	// Récupère la clé API pour charger la carte.
	APIKey := os.Getenv("APIKey")

	// Envoi de l'adresse dans la barre de recherche de la carte
	encodedAddress := url.QueryEscape(place)
	requestURL := fmt.Sprintf("https://eu1.locationiq.com/v1/search.php?key=%s&q=%s&format=json", APIKey, encodedAddress)

	maxBytes := 100 * 1024

	// Gestion des erreurs dans la requête
	resp, err := http.Get(requestURL)
	if err != nil {
		log.Print("error making geocoding request to LocationIQ: ", err)
		return LatLong{}, false
	}
	defer resp.Body.Close()

	limitedBody := io.LimitReader(resp.Body, int64(maxBytes))
	content, err := io.ReadAll(limitedBody)
	if err != nil {
		log.Print("error reading LocationIQ geocoding response body: ", err)
		return LatLong{}, false
	}

	if resp.StatusCode != http.StatusOK {
		log.Printf("LocationIQ Geocoder returned non-OK status: %v - %v", resp.StatusCode, string(content))
		return LatLong{}, false
	}

	// Résultats de recherche de l'API carte pour le lieu demandé
	var searchResults []LatLong

	err = json.Unmarshal(content, &searchResults)
	if err != nil {
		log.Print("error unmarshaling LocationIQ geocoding response : ", err)
		return LatLong{}, false
	}

	// Garde le lieu le plus pertinent parmi les résultats de recherche
	result := searchResults[0]

	return result, true
}
