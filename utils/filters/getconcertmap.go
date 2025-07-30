package filters

import (
	"groupie-tracker/utils"
	"sync"
)

// Récupère et normalise les lieux de concerts pour tous les artistes
func getConcertMap(artists []utils.Artist, citymap map[string]string) map[int][]string {
	concertmap := make(map[int][]string)
	var concertmu sync.Mutex
	var wg sync.WaitGroup

	wg.Add(len(artists))
	for _, artist := range artists {
		go func(artistID int) {
			defer wg.Done()
			basicLocation := utils.GetDateLocations(artistID)
			normalized := make([]string, len(basicLocation))

			for i, loc := range basicLocation {
				normalized[i] = normalizeLocation(loc.Location, citymap)
			}

			concertmu.Lock()
			concertmap[artistID] = normalized
			concertmu.Unlock()
		}(artist.ID)
	}
	wg.Wait()
	return concertmap
}
