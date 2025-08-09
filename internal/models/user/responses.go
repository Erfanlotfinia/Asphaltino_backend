package user

import (
	"time"
	"asphaltino_api/internal/models"
)

type GetUsersResponse struct {
	Users []models.User `json:"users"`
	Total int           `json:"total"`
}

type UserWithDeviceResponse struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	Devices   []Device  `json:"devices"`
}

type DashboardResponse struct {
	TotalUsers  int                      `json:"total_users"`
	ActiveUsers int                      `json:"active_users"`
	RecentUsers []models.User                   `json:"recent_users"`
	UserStats   map[string]int           `json:"user_stats"`
	Devices     []UserWithDeviceResponse `json:"devices"`
}

type Device struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Type   string `json:"type"`
	Status string `json:"status"`
	UserID int    `json:"user_id"`
}
