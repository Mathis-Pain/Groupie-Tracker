package filters

import (
	"groupie-tracker/utils"
	"strings"
	"sync"
)

func FilterByLocations(artists []utils.Artist, request string) []utils.Artist {

	request = strings.ToLower(request)
	concertmap := BuildCityMap(request, artists)

	// Création de la liste filtrée selon les lieux de concert
	var filteredList []utils.Artist
	var filtermu sync.Mutex
	var wg sync.WaitGroup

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
