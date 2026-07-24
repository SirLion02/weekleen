package db

import "weekleen/internal/model"

// Repository defines the data‑access contract needed by the handlers.
// At the moment we only need the dashboard data, but more methods can be added
// when the application grows (e.g., session persistence, user lookup, etc.).
type Repository interface {
	GetDashboardData() (model.DashboardData, error)
}
