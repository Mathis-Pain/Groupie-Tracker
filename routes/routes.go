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

	//Route List artists
	mux.HandleFunc("/artistlist", handlers.ArtistListHandler)
	// Route page artist
	mux.HandleFunc("/artist/", handlers.ArtistHandler)
	// Search barre
	mux.HandleFunc("/search", middleware.OnlyGET(handlers.SearchHandler))
	// static file
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	return mux
}
