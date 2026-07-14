package handlers

import (
	"html/template"
	"net/http"
)

type Achievement struct {
	Icon      string
	Nama      string
	BgColor   string
	TextColor string
}

type SesiCleanup struct {
	Lokasi  string
	Tanggal string
	Kg      string
	XP      int
}

type DashboardData struct {
	Nama         string
	Level        int
	TotalXP      int
	TotalSesi    int
	TotalKg      string
	HVP          string
	LVP          string
	Org          string
	Res          string
	SesiTerbaru  []SesiCleanup
	Achievements []Achievement
}

// TODO: ganti hardcoded data dengan query dari internal/db setelah koneksi Postgres siap
func DashboardHandler(w http.ResponseWriter, r *http.Request) {
	data := DashboardData{
		Nama:      "Layen",
		Level:     5,
		TotalXP:   1240,
		TotalSesi: 12,
		TotalKg:   "45.8",
		HVP:       "12",
		LVP:       "10",
		Org:       "20",
		Res:       "3.8",
		SesiTerbaru: []SesiCleanup{
			{Lokasi: "Depok, Jawa Barat", Tanggal: "12 Okt 2023", Kg: "9.5", XP: 112},
			{Lokasi: "Jakarta Selatan", Tanggal: "05 Okt 2023", Kg: "4.2", XP: 50},
		},
		Achievements: []Achievement{
			{Icon: "🏆", Nama: "1kg Club", BgColor: "bg-yellow-50", TextColor: "text-yellow-700"},
			{Icon: "⭐", Nama: "Eco Hero", BgColor: "bg-blue-50", TextColor: "text-blue-700"},
		},
	}

	tmpl, err := template.ParseFiles("template/base.html", "template/dashboard.html")
	if err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base.html", data); err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
		return
	}
}
