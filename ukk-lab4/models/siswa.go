package models

type DataSiswa struct {
	NamaS   string
	Absen   int
	Jurusan string
	Foto    string
}

var IsiSiswa = []DataSiswa{
	{"Alfian Maulana", 1, "PPLG", "https://web-smkn4.vercel.app/_nuxt/alfian.8f3f5d6a.png"},
	{"Rizky Ramadhan", 2, "PPLG", "https://web-smkn4.vercel.app/_nuxt/rizky.0b0e3c7e.png"},
	{"Fadhlan Maulana", 3, "PPLG", "https://web-smkn4.vercel.app/_nuxt/fadhlan.2f4e1c7e.png"},
	{"Muhammad Farhan", 4, "PPLG", "https://web-smkn4.vercel.app/_nuxt/farhan.aa1c3d7e.png"},
	{"Naufal Ramadhan", 5, "PPLG", "https://web-smkn4.vercel.app/_nuxt/naufal.1a2b3c4d.png"},
	{"Dimas Pratama", 6, "PPLG", "https://web-smkn4.vercel.app/_nuxt/dimas.4d5e6f7g.png"},
	{"Aldi Saputra", 7, "PPLG", "https://web-smkn4.vercel.app/_nuxt/aldi.7g8h9i0j.png"},
	{"Rafi Maulana", 8, "PPLG", "https://web-smkn4.vercel.app/_nuxt/rafi.0j9i8h7g.png"},
}