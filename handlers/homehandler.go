package handlers

import (
	"html/template"
	"log"
	"net/http"
)

var HomeHtml = template.Must(template.ParseFiles("templates/home.html"))

func HomeHandler(w http.ResponseWriter, _ *http.Request) {
	err := HomeHtml.Execute(w, nil)
	if err != nil {
		http.Error(w, "Erreur interne du serveur", http.StatusInternalServerError)
		log.Printf("Erreur lors de l'exécution du template HomeHtml: %v", err)
	}
}
