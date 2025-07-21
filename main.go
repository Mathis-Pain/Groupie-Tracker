package main

import (
	"encoding/json"
	"fmt"
	"groupie-tracker/utils"
	"html/template"
	"io"
	"log"
	"net/http"
)

type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
}

func getArtists(jsonURL string) []Artist {

	// HTTP GET request
	resp, err := http.Get(jsonURL) // Récupère les données du fichier json (ou renvoie une erreur)
	if err != nil {
		return nil
	}
	defer resp.Body.Close() // Libère la mémoire crée pour la lecture du fichier à la fin de la fonction

	// HTTP status code (200 OK).
	if resp.StatusCode != http.StatusOK {
		return nil
	}

	// Lis les données récupérées
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}

	// Crée une slice de structures Artist
	var artists []Artist

	// Replis chaque structure de la slice avec les données de l'artiste correspondant
	err = json.Unmarshal(body, &artists)
	if err != nil {
		return nil
	}

	return artists
}

func main() {
	artists := getArtists("https://groupietrackers.herokuapp.com/api/artists")
	if artists == nil {
		return
	}

	// Démarrage serveur
	//creation de la variable utilisé comme routeur
	mux := http.NewServeMux()

	tmpl := template.Must(template.ParseFiles("templates/home.html"))

	// Route d'accueil : uniquement si URL = "/"
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		if r.URL.Path != "/" {
			utils.NotFoundHandler(w, r)
			return
		}

		data := struct {
			Artists []Artist
		}{
			Artists: artists,
		}
		//handlers.HomeHandler(w, r)
		err := tmpl.Execute(w, data)
		if err != nil {
			log.Println("Non execution template")
			utils.InternalServError(w)

		}
	})

	// fs cree un gestionnaire de fichier capable de repondre au requete http en renvoyant des fichier du dossier static
	// Fichiers statiques
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	fmt.Println("Serveur démarré sur http://localhost:8080 ...")
	http.ListenAndServe(":8080", mux)

}
