package handlers

import (
	"html/template"
	"net/http"
	"ukk-lab4/models"
)

func EskulHandler(w http.ResponseWriter, r *http.Request) {
	page := struct {
		Title string
		Eskul []models.DataEskul
	}{
		Title: "Ekstrakurikuler SMKN 4 Tasikmalaya",
		Eskul: models.IsiEskul,
	}

	tmpl, err := template.ParseFiles("templates/eskul.html","templates/layout.html")
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, page); err != nil {
		http.Error(w, "Render error: "+err.Error(), http.StatusInternalServerError)
	}
}