package main

import (
	"fmt"
	"groupie-tracker/routes"
	"log"
	"net/http"
)

func main() {
	mux := routes.InitRoutes()

	fmt.Println("Serveur démarré sur http://localhost:8080 ...")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal("Erreur serveur : ", err)
	}
}
