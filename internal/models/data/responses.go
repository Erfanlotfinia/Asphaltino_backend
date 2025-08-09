package data

import "time"

type StatsResponse struct {
	TotalRecords   int                    `json:"total_records"`
	TodayRecords   int                    `json:"today_records"`
	WeeklyRecords  int                    `json:"weekly_records"`
	MonthlyRecords int                    `json:"monthly_records"`
	RecordsByType  map[string]int         `json:"records_by_type"`
	RecentActivity []ActivityLog          `json:"recent_activity"`
	Trends         map[string]interface{} `json:"trends"`
}

type ActivityLog struct {
	ID        int       `json:"id"`
	Action    string    `json:"action"`
	UserID    int       `json:"user_id"`
	Timestamp time.Time `json:"timestamp"`
	Details   string    `json:"details"`
}
