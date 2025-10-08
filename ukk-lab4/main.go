package main

import (
	"fmt"
	"log"
	"net/http"
	"ukk-lab4/handlers"
)

func main() {
	http.HandleFunc("/", handlers.BerandaHandler)
	http.HandleFunc("/profil", handlers.ProfilHandler)
	http.HandleFunc("/galeri", handlers.GaleriHandler)
	http.HandleFunc("/ekstrakulikuler", handlers.EskulHandler)
	http.HandleFunc("/berita", handlers.BeritaDetailHandler)
	http.HandleFunc("/ekstrakulikuler-d", handlers.EskulDetailHandler)

	fmt.Println("Server is running derr... http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}