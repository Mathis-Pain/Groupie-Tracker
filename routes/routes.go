package routes

import (
	"groupie-tracker/handlers"
	"groupie-tracker/middleware"
	"groupie-tracker/utils"
	"net/http"
)

func InitRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	// Route Home
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			utils.NotFoundHandler(w)
			return
		}
		handlers.HomeHandler(w, r)
	})

	mux.HandleFunc("/artistlist", handlers.ArtistListHandler)

	mux.HandleFunc("/artist/", handlers.ArtistHandler)

	mux.HandleFunc("/search", middleware.OnlyGET(handlers.SearchHandler))

	mux.HandleFunc("/artistlist/filter", middleware.OnlyGET(handlers.FilterHandlers))

	mux.HandleFunc("/suggest", middleware.OnlyGET(handlers.SuggestHandler))

	mux.HandleFunc("/api/geocode", middleware.OnlyPOST(handlers.GeoHandler))

	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	return mux
}
