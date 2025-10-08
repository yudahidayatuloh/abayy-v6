package models

type DataEskul struct {
	ID 	 int
	NamaE   string
	Desc []string
	Foto string
}

var IsiEskul = []DataEskul{
	{
				ID: 1,
        NamaE: "Sepak Bola",
        Desc: []string{
					"Permainan yang menggunakan kaki",
					"Tujuannya memasukkan bola ke gawang lawan",
					"Memerlukan kerja sama tim",
				},
        Foto:  "https://d1vbn70lmn1nqe.cloudfront.net/prod/wp-content/uploads/2022/11/03042609/Wajib-Tahu-Ini-X-Teknik-Dasar-Sepak-Bola.jpg.webp",
    },
    {
				ID: 2,
        NamaE: "Basket",
        Desc: []string{
					"Permainan yang menggunakan tangan",
					"Tujuannya memasukkan bola ke keranjang lawan",
					"Memerlukan kecepatan dan ketepatan",
				},
        Foto:  "https://froyonion.sgp1.cdn.digitaloceanspaces.com/images/blogdetail/dcc9bb715c36ec65cb5c7e25dad2a0371db09b83.jpg",
    },
    {
				ID: 3,
        NamaE: "Pencak Silat",
        Desc:  []string{
					"Seni bela diri tradisional Indonesia",
					"Memadukan gerakan indah dan teknik bertarung",
					"Melatih disiplin, konsentrasi, dan fisik",
				},
        Foto:  "https://www.riauonline.co.id/foto/bank/images2/Ilustrasi-silat.jpg",
    },
}