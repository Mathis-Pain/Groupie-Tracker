package filters

import (
	"groupie-tracker/utils"
	"strings"
	"sync"
)

// Filtre les artistes selon une requête (ville/état/pays)
func filterArtistsByRequest(artists []utils.Artist, request string, concertmap map[int][]string) []utils.Artist {
	request = strings.ToLower(request)
	var filteredList []utils.Artist
	var filtermu sync.Mutex
	var wg sync.WaitGroup

	wg.Add(len(artists))
	for _, artist := range artists {
		go func(current utils.Artist) {
			defer wg.Done()
			if concerts, ok := concertmap[current.ID]; ok {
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
