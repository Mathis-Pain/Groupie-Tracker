package handlers

import (
	"html/template"
	"net/http"
)

var HomeHtml = template.Must(template.ParseFiles("templates/home.html"))

func HomeHandler(w http.ResponseWriter, _ *http.Request) {
	HomeHtml.Execute(w, nil)
}
