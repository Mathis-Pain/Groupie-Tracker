package main

import (
	"fmt"
	"groupie-tracker/middleware"
	"groupie-tracker/routes"
	"log"
	"net/http"
)

func main() {
	mux := middleware.LoggingErrorMiddleware("log/errors.log")(middleware.LoggingMiddleware("log/access.log")(routes.InitRoutes()))
	fmt.Println("Serveur démarré sur http://localhost:5080 ...")
	if err := http.ListenAndServe(":5080", mux); err != nil {
		log.Fatal("Erreur serveur : ", err)
	}
}
