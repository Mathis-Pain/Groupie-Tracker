package handlers

import (
	"groupie-tracker/utils"
	"groupie-tracker/utils/filters"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Filters struct {
	Location   string
	Year       int
	FirstAlbum int
	Members    []int
}

func FilterHandlers(w http.ResponseWriter, r *http.Request) {

	var FilterList Filters
	// Récupère les demandes de filtres dans l'URL
	FilterList.Location = strings.ToLower(r.URL.Query().Get("location"))
	FilterList.Year, _ = strconv.Atoi(r.URL.Query().Get("creationyear"))
	FilterList.FirstAlbum, _ = strconv.Atoi(r.URL.Query().Get("firstalbum"))

	if len(FilterList.Location) > 100 {
		utils.StatusBadRequest(w)
		return
	}

	members := r.URL.Query()["members"]
	for _, s := range members {
		n, _ := strconv.Atoi(string(s))
		FilterList.Members = append(FilterList.Members, n)
	}

	// Recrée la liste des artistes
	artists := utils.FullArtistList

	// Premier tri par rapport à la date de début de carrière (si ce n'est pas la date par défaut)
	if FilterList.Year != 1965 {
		artists = filters.FilterByCreationDate(artists, FilterList.Year)
	}
	// Deuxième tri par rapport à la sortie du premier album (si ce n'est pas la date par défaut)
	if FilterList.FirstAlbum != 1965 {
		artists = filters.FilterByFirstAlbum(artists, FilterList.FirstAlbum)
	}
	// Troisième tri par rapport au nombre de membres (si un nombre a été sélectionné)
	if len(FilterList.Members) != 0 {
		artists = filters.FilterByMembers(artists, FilterList.Members)
	}
	// Dernier tri par rapport aux villes où le groupe donne des concerts (si une donnée est présente)
	if FilterList.Location != "" {
		artists = filters.FilterByLocations(artists, FilterList.Location)
	}

	data := struct {
		Artists []utils.Artist
	}{
		Artists: artists,
	}

	err := artistListHmtl.Execute(w, data)
	if err != nil {
		log.Println("Non execution template")
		utils.InternalServError(w)
	}
}
