package routes

import (
	"groupie-tracker/handlers"
	"groupie-tracker/utils"
	"net/http"
)

func InitRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	// Route d'accueil
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			utils.NotFoundHandler(w, r)
			return
		}
		handlers.HomeHandler(w, r)
	})

	// Liste des artistes
	mux.HandleFunc("/artistlist", handlers.ArtistListHandler)

	// Fichiers statiques
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	return mux
}
