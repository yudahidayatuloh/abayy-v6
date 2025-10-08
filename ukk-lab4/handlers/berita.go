package handlers

import (
	"net/http"
	"strconv"
	"ukk-lab4/models"
	"html/template"
)

func BeritaDetailHandler(w http.ResponseWriter, r *http.Request) {
	idstr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idstr)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	var beritaDetail models.DataBerita
	found := false
	for _, b := range models.IsiBerita {
		if b.ID == id {
			beritaDetail = b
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
		Berita models.DataBerita
	}{
		Title: beritaDetail.Judul,
		Berita: beritaDetail,
	}

	tmpl, err := template.ParseFiles("templates/berita_detail.html", "templates/layout.html")
	if err != nil {
		http.Error(w, "Template error: " + err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, page); err != nil {
		http.Error(w, "Render error: " + err.Error(), http.StatusInternalServerError)
	}
}