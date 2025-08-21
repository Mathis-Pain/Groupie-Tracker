package filters

import (
	"groupie-tracker/models"
	"strings"
	"sync"
)

func FilterByLocations(artists []models.Artist, request string) []models.Artist {

	request = strings.ToLower(request)
	concertmap := BuildCityMap(request, artists)

	// Création de la liste filtrée selon les lieux de concert
	var filteredList []models.Artist
	var filtermu sync.Mutex
	var wg sync.WaitGroup

	// Vérifie pour chaque artiste s'il donne un concert dans l'un des lieux demandés
	wg.Add(len(artists))
	for _, artist := range artists {
		go func(current models.Artist) {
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
