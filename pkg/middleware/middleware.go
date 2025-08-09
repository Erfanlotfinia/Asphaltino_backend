package middleware

import (
	"asphaltino_api/pkg/logger"
	"bytes"
	"fmt"
	"io"
	"time"

	"github.com/fatih/color"
	"github.com/gin-gonic/gin"
)

// ErrorHandler middleware for global error handling
func ErrorHandler(log logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			for _, e := range c.Errors {
				log.Error("Request error",
					logger.String("error", e.Error()),
					logger.String("path", c.Request.URL.Path),
					logger.String("method", c.Request.Method))
			}
		}
	}
}

// ColoredGinLogger returns a colored logger middleware for Gin
func ColoredGinLogger(log logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Create a copy of the request body
		var requestBody []byte
		if c.Request.Body != nil {
			requestBody, _ = io.ReadAll(c.Request.Body)
			// Reset the request body for further handlers
			c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		c.Next()

		end := time.Now()
		latency := end.Sub(start)

		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		var statusColor, methodColor, resetColor string

		// Apply colors based on status code
		if statusCode >= 200 && statusCode < 300 {
			statusColor = color.GreenString("%d", statusCode)
		} else if statusCode >= 300 && statusCode < 400 {
			statusColor = color.YellowString("%d", statusCode)
		} else {
			statusColor = color.RedString("%d", statusCode)
		}

		// Apply colors based on HTTP method
		switch method {
		case "GET":
			methodColor = color.BlueString(method)
		case "POST":
			methodColor = color.GreenString(method)
		case "PUT":
			methodColor = color.YellowString(method)
		case "DELETE":
			methodColor = color.RedString(method)
		default:
			methodColor = color.WhiteString(method)
		}

		resetColor = color.WhiteString("")

		if raw != "" {
			path = path + "?" + raw
		}

		// Log with colors
		logMsg := fmt.Sprintf("%s %s%s %s%s %s",
			methodColor, resetColor,
			path,
			statusColor, resetColor,
			latency)

		if statusCode >= 400 {
			log.Error(logMsg,
				logger.String("client_ip", clientIP),
				logger.String("method", method),
				logger.String("path", path),
				logger.Int("status", statusCode),
				logger.String("latency", latency.String()))
		} else {
			log.Info(logMsg,
				logger.String("client_ip", clientIP),
				logger.String("method", method),
				logger.String("path", path),
				logger.Int("status", statusCode),
				logger.String("latency", latency.String()))
		}
	}
}

// RequestID adds a unique request ID to each request
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Generate a unique request ID
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = fmt.Sprintf("%d", time.Now().UnixNano())
		}

		c.Set("RequestID", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}
