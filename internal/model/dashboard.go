package model

// Achievement menggambarkan satu pencapaian pada dashboard.
type Achievement struct {
	Icon      string
	Nama      string
	BgColor   string
	TextColor string
}

// SesiCleanup menyimpan data satu sesi pembersihan.
type SesiCleanup struct {
	Lokasi  string
	Tanggal string
	Kg      string
	XP      int
}

// DashboardData adalah struktur data yang dipakai untuk merender halaman dashboard.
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
