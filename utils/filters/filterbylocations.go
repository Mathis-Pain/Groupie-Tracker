package filters

import (
	"groupie-tracker/utils"
	"strings"
	"sync"
)

// Fonction pour ne garder que les groupes ayant des concerts dans l'une des villes, pays ou états (USA, Canada, Australie) demandés
func FilterByLocations(artists []utils.Artist, request string) []utils.Artist {
	citystate := CityAndState()
	request = strings.ToLower(request)
	citymap := make(map[string]string)

	for _, item := range citystate {
		for _, name := range item.Cities {
			citymap[strings.ToLower(name)] = item.State
		}
	}

	// Récupère la liste des lieux de concert pour chaque artiste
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
			basicLocation := utils.GetDateLocations(artistID)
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

	// Création de la liste filtrée selon les lieux de concert
	var filteredList []utils.Artist
	var filtermu sync.Mutex

	// Vérifie pour chaque artiste s'il donne un concert dans l'un des lieux demandés
	wg.Add(len(artists))
	for _, artist := range artists {
		go func(current utils.Artist) {
			defer wg.Done()
			artistID := current.ID
			if concerts, ok := concertmap[artistID]; ok {
				for _, place := range concerts {
					if strings.Contains(place, request) {
						filtermu.Lock()
						filteredList = append(filteredList, current)
						filtermu.Unlock()
						return
					}
				}
			}
		}(artist)
	}
	wg.Wait()

	return filteredList
}
