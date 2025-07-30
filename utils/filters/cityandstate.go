package filters

import (
	"encoding/json"
	"groupie-tracker/utils"
	"io"
	"os"
	"strings"
	"sync"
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

func BuildCityMap(request string, artists []utils.Artist) map[int][]string {
	citystate := CityAndState()

	citymap := make(map[string]string)

	for _, item := range citystate {
		for _, name := range item.Cities {
			citymap[strings.ToLower(name)] = item.State
		}
	}

	// Récupère la liste des lieux de concert pour chaque artiste
	concertmap := FillConcertMap(artists, citymap)
	return concertmap
}

func FillConcertMap(artists []utils.Artist, citymap map[string]string) map[int][]string {
	concertmap := make(map[int][]string)
	// Empêche les processus parallèles d'écrire sur le fichier exactement en même temps (évite les corruptions de données)
	var concertmu sync.Mutex
	// Préparation des processus parallèles (goroutines)
	var wg sync.WaitGroup
	wg.Add(len(artists))

	for _, artist := range artists {
		// Goroutines pour chaque artiste : se lancent simultanément plutôt que de loop par chaque artiste
		go func(artistID int) {
			defer wg.Done()
			// Récupère la liste des lieux de concerts de l'artiste et prépare la slice pour la liste mise à jour
			basicLocation := utils.GetDateLocations(artistID, 1)
			artistconcert := make([]string, len(basicLocation))

			// Parcourt la liste des lieux de concert pour la mettre à jour (minuscules, ajouter l'état, ajouter le pays)
			for i, loc := range basicLocation {
				// Met en minuscules les donnéed présente dans la liste des lieux
				current := strings.ToLower(loc.Location)

				// Pour chaque ville trouvée, vérifie s'il faut rajouter un état à la suite (par exemple Californie pour Los Angeles)
				for name, state := range citymap {
					if strings.Contains(current, name) {
						if !strings.Contains(current, strings.ToLower(state)) {
							current += ", " + strings.ToLower(state)
							break
						}
					}
				}
				// Met à jour le lieu du concert dans la liste des lieux
				artistconcert[i] = current
			}

			// Bloque temporairement le fichier pour que deux goroutines n'écrivent pas dessus en même temps
			concertmu.Lock()
			// Ajoute les lieux de concert pour l'ID de l'artiste
			concertmap[artistID] = artistconcert
			// Débloque le fichier
			concertmu.Unlock()

		}(artist.ID)
	}
	wg.Wait()
	// Fin des goroutines

	return concertmap
}
