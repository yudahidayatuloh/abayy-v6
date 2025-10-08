package handlers

import (
	"html/template"
	"net/http"
	"ukk-lab4/models"
	"ukk-lab4/utils"
)

func BerandaHandler(w http.ResponseWriter, r *http.Request) {
	maxGaleri := 3
	galeriTampil := models.IsiGaleri
	if len(galeriTampil) > maxGaleri {
			galeriTampil = galeriTampil[:maxGaleri]
	}
	
	var jurusanDgnWarna []models.DataJurusan
	for _, j := range models.IsiJurusan {
		j.Warna = utils.RandomWarna(j.NamaJ)
		jurusanDgnWarna = append(jurusanDgnWarna, j)
	}

	page := struct {
		Title   string
		Jurusan []models.DataJurusan
		Berita	[]models.DataBerita
		Galeri []models.DataGaleri
		JumlahJ int
		JumlahS int
		JumlahG int
		Profil models.DataProfil
	}{
		Title:   "Beranda",
		Jurusan: jurusanDgnWarna,
		Berita: models.IsiBerita,
		Galeri: galeriTampil,
		JumlahJ: len(models.IsiJurusan),
		JumlahS: len(models.IsiSiswa),
		JumlahG: len(models.IsiGuru),
		Profil: models.IsiProfil,
	}

	tmpl, err := template.ParseFiles("templates/beranda.html", "templates/layout.html")
	if err != nil {
		http.Error(w, "Template error: " + err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, page); err != nil {
		http.Error(w, "Render error: " + err.Error(), http.StatusInternalServerError)
	}
}