package logger

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type LogEntry struct {
	Level     string  `json:"level"`
	Timestamp float64 `json:"ts"`
	Caller    string  `json:"caller"`
	Message   string  `json:"msg"`
	Component string  `json:"component,omitempty"`
	Lifecycle string  `json:"lifecycle,omitempty"`
	Port      string  `json:"port,omitempty"`
	Mode      string  `json:"mode,omitempty"`
	Count     int     `json:"services_count,omitempty"`
}

func FormatJSONLog(jsonLog string) string {
	var entry LogEntry
	if err := json.Unmarshal([]byte(jsonLog), &entry); err != nil {
		return jsonLog // Return original if parsing fails
	}

	// Convert timestamp to readable format
	timestamp := time.Unix(int64(entry.Timestamp), int64((entry.Timestamp-float64(int64(entry.Timestamp)))*1e9))
	timeStr := timestamp.Format("2006-01-02T15:04:05-07:00")

	// Convert level to 3-letter code
	levelCode := strings.ToUpper(entry.Level[:3])

	// Format message with emojis and additional context
	message := formatMessage(entry)

	return fmt.Sprintf("%s %s %s", timeStr, levelCode, message)
}

func formatMessage(entry LogEntry) string {
	switch {
	case strings.Contains(entry.Message, "Initializing services"):
		return "Initializing dependencies..."
	case strings.Contains(entry.Message, "Ready") && entry.Component == "CONTAINER":
		return "✅ Dependencies initialized successfully"
	case strings.Contains(entry.Message, "Server initialized"):
		return fmt.Sprintf("✅ Server started successfully on port %s (mode: %s)", entry.Port, entry.Mode)
	default:
		return entry.Message
	}
}
