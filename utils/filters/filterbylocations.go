package filters

import "groupie-tracker/utils"

func FilterByLocations(artists []utils.Artist, request string) []utils.Artist {
	citymap := buildCityMap()
	concertmap := getConcertMap(artists, citymap)
	return filterArtistsByRequest(artists, request, concertmap)
}
