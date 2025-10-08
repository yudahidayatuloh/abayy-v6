package handlers

import (
	"net/http"
	"strconv"
	"ukk-lab4/models"
	"html/template"
)

func EskulDetailHandler(w http.ResponseWriter, r *http.Request) {
	idstr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idstr)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	var eskulDetail models.DataEskul
	found := false
	for _, e := range models.IsiEskul {
		if e.ID == id {
			eskulDetail = e
			found = true
			break
		}
	}

	if !found {
		http.NotFound(w, r)
		return
	}

	page := struct {
		Title string
		Eskul models.DataEskul
	}{
		Title: eskulDetail.NamaE,
		Eskul: eskulDetail,
	}

	tmpl, err := template.ParseFiles("templates/eskul_detail.html", "templates/layout.html")
	if err != nil {
		http.Error(w, "Template error: " + err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, page); err != nil {
		http.Error(w, "Render error: " + err.Error(), http.StatusInternalServerError)
	}
}