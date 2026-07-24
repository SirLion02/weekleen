package db

import "weekleen/internal/model"

// MockRepo is a very lightweight in‑memory implementation that satisfies
// Repository. It returns the same hard‑coded DashboardData that the
// previous handler used. This allows the application to keep working while
// we introduce the DI pattern; the real Postgres implementation can replace
// this later without changing any handler code.

type MockRepo struct{}

func (m *MockRepo) GetDashboardData() (model.DashboardData, error) {
	// Hard‑coded data – identical to the previous literal in the handler.
	data := model.DashboardData{
		Nama:         "Layen",
		Level:        5,
		TotalXP:      1240,
		TotalSesi:    12,
		TotalKg:      "45.8",
		HVP:          "12",
		LVP:          "10",
		Org:          "20",
		Res:          "3.8",
		SesiTerbaru:  []model.SesiCleanup{{Lokasi: "Depok, Jawa Barat", Tanggal: "12 Okt 2023", Kg: "9.5", XP: 112}, {Lokasi: "Jakarta Selatan", Tanggal: "05 Okt 2023", Kg: "4.2", XP: 50}},
		Achievements: []model.Achievement{{Icon: "🏆", Nama: "1kg Club", BgColor: "bg-yellow-50", TextColor: "text-yellow-700"}, {Icon: "⭐", Nama: "Eco Hero", BgColor: "bg-blue-50", TextColor: "text-blue-700"}},
	}
	return data, nil
}
