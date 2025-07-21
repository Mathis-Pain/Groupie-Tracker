package main

import (
	"fmt"
	"groupie-tracker/handlers"
	"groupie-tracker/utils"
	"net/http"
)

func main() {

	// Démarrage serveur
	//creation de la variable utilisé comme routeur
	mux := http.NewServeMux()

	// Route d'accueil : uniquement si URL = "/"
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		if r.URL.Path != "/" {
			utils.NotFoundHandler(w, r)
			return
		}
		handlers.HomeHandler(w, r)
	})

	mux.HandleFunc("/artistlist", handlers.ArtistListHandler)

	// fs cree un gestionnaire de fichier capable de repondre au requete http en renvoyant des fichier du dossier static
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	fmt.Println("Serveur démarré sur http://localhost:8080 ...")
	http.ListenAndServe(":8080", mux)

}
