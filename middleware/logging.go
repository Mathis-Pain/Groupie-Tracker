package middleware

import (
	"log"
	"net/http"
	"os"
	"time"
)

func LoggingMiddleware(logpath string) func(http.Handler) http.Handler {

	// ouverture(ou création) du fichier de log, choix des paramètres, gestion d'erreur
	logFile, err := os.OpenFile(logpath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("Erreur à l'ouverture du fichier de log : %v", err)
	}

	//logger "écrit" dans le fichier logFile, on prend comme seuls préfixes les flags std
	logger := log.New(logFile, "", log.LstdFlags)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			start := time.Now()

			next.ServeHTTP(w, r)

			duration := time.Since(start)
			logger.Printf("%s %s %s (%s)\n", r.RemoteAddr, r.Method, r.URL.Path, duration)
		})
	}
}
