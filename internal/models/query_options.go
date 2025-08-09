package models

import "time"

// DataQueryOptions provides options for querying data
type DataQueryOptions struct {
	Limit     int        `json:"limit"`
	Offset    int        `json:"offset"`
	StartTime *time.Time `json:"start_time"`
	EndTime   *time.Time `json:"end_time"`
	OrderBy   string     `json:"order_by"`
	OrderDesc bool       `json:"order_desc"`
}
