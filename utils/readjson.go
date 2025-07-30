package utils

import (
	"io"
	"net/http"
)

func ReadJson(jsonUrl string) []byte {

	resp, err := http.Get(jsonUrl) // Récupère les données du fichier json (ou renvoie une erreur)
	if err != nil {
		return nil
	}

	defer resp.Body.Close() // Libère la mémoire crée pour la lecture du fichier à la fin de la fonction

	// HTTP status code (200 OK).
	if resp.StatusCode != http.StatusOK {
		return nil
	}

	//Limiter la taille du fichier lue | sécurité

	limitedBody := io.LimitReader(resp.Body, 25000)

	//Lire la totalité du fichier
	content, err := io.ReadAll(limitedBody)
	if err != nil {
		return nil
	}

	return content
}
