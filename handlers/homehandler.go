package handlers

import (
	"html/template"
	"net/http"
)

var homehtml = template.Must(template.ParseFiles("templates/home.html"))

func HomeHandler(w http.ResponseWriter, _ *http.Request) {
	homehtml.Execute(w, nil)
}
