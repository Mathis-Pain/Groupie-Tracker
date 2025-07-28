package filters

import (
	"encoding/json"
	"io"
	"os"
)

type CityAndStates struct {
	State  string
	Cities []string
}

// Crée une structure pour ranger les villes par état et par pays (pour le fonctionnement interne de FilterByLocations)
func CityAndState() []CityAndStates {
	jsonFile, err := os.Open("./static/statescities.json")
	if err != nil {
		return nil
	}

	defer jsonFile.Close()

	content, err := io.ReadAll(jsonFile)
	if err != nil {
		return nil
	}

	var cityandstate []CityAndStates

	err = json.Unmarshal(content, &cityandstate)
	if err != nil {
		return nil
	}

	return cityandstate
}
