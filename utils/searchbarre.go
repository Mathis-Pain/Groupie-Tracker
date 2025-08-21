package utils

import "groupie-tracker/models"

var FullSearchData []SearchBarreData

type SearchBarreData struct {
	Artists  models.Artist
	LocDates []models.AdaptedDateLoc
}

func InitSearchData() []SearchBarreData {
	var dataList []SearchBarreData
	for _, artist := range FullArtistList {
		locDate := GetDateLocations(artist.ID) // []models.AdaptedDateLoc
		data := SearchBarreData{
			Artists:  artist,
			LocDates: locDate,
		}
		dataList = append(dataList, data)
	}
	FullSearchData = dataList
	return FullSearchData
}
