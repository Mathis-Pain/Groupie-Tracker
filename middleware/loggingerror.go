package middleware

import (
	"log"
	"net/http"
	"os"
)

// struct error qui embed la réponse http et son status code
type errorRecorder struct {
	http.ResponseWriter
	status int
}

// méthode qui récupère le status code et le stocke
// on remplace le comportement par défaut de ResponseWriter
func (r *errorRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func LoggingErrorMiddleware(logpath string) func(http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			//ouvrir le fichier
			logFile, err := os.OpenFile(logpath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				log.Fatalf("Erreur à l'ouverture du fichier : %v", err)
				return
			}

			logger := log.New(logFile, "ERROR ", log.LstdFlags)

			//créer un errorRecorder avec status par défaut
			rec := &errorRecorder{w, http.StatusOK}

			//appeler le handler
			next.ServeHTTP(rec, r)

			//si status >= 400, écrire une ligne dans le fichier
			if rec.status >= 400 {
				logger.Printf("%s %s - %s [%d]", r.RemoteAddr, r.Method, r.URL.Path, rec.status)
			}
		})
	}
}
