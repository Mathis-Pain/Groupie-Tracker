package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type LatLong struct {
	Latitude  string `json:"lat"` // Latitude string
	Longitude string `json:"lon"` // Longitude string
	Icon      string `json:"icon"`
}

type Coordinates struct {
	Latitude  float64
	Longitude float64
	Icon      string
	Name      string
}

// Récupère la clé API pour charger la carte.
// !! A passer en variable d'environnement si le site est déployé plus tard pour raisons de sécurité
var APIKey = "pk.c739f98a366eb327fb9c960e4381dc25"

func ExtractCoordinates(place string) (LatLong, bool) {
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
		log.Printf("LocationIQ Geocoder returned non-OK status: %v - %v", resp.StatusCode, content)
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

func ConvertCoordinates(result LatLong, place string) Coordinates {
	var converted Coordinates
	lat, err := strconv.ParseFloat(result.Latitude, 64)
	if err != nil {
		log.Print("error converting latitude.")
		return Coordinates{}
	}
	lon, err2 := strconv.ParseFloat(result.Longitude, 64)
	if err2 != nil {
		log.Print("error converting longitude.")
		return Coordinates{}
	}

	converted.Latitude = lat
	converted.Longitude = lon
	converted.Icon = result.Icon
	// Récupération du nom de la ville seulement (sans le pays, l'état, etc)
	parts := strings.Split(place, ",")
	converted.Name = parts[0]

	return converted
}

func GetCoordinates(place string) Coordinates {
	// Récupère les coordonées GPS du lieu demandé
	result, valid := ExtractCoordinates(place)
	if !valid {
		return Coordinates{}
	}
	coordinates := ConvertCoordinates(result, place)
	time.Sleep(550 * time.Millisecond)
	return coordinates
}
