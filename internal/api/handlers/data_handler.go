package handlers

import (
	"asphaltino_api/internal/domain/data"
	"asphaltino_api/internal/interfaces"
	"asphaltino_api/internal/pkg/errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// DataHandler handles HTTP requests for data points.
type DataHandler struct {
	dataService interfaces.DataService
}

// NewDataHandler creates a new DataHandler.
func NewDataHandler(dataService interfaces.DataService) *DataHandler {
	return &DataHandler{
		dataService: dataService,
	}
}

// CreateData godoc
// @Summary Create a new data point
// @Description Create a new data point from an IoT device
// @Tags data
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param data body data.CreateDataInput true "Data point creation input"
// @Success 201 {object} models.Data "Data point created successfully"
// @Failure 400 {object} map[string]string "Invalid input"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Device not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/v1/data [post]
func (h *DataHandler) CreateData(c *gin.Context) {
	var input data.CreateDataInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(errors.NewBadRequestError(err.Error()))
		return
	}

	dataPoint, err := h.dataService.CreateData(c.Request.Context(), &input)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, dataPoint)
}

// BulkCreateData godoc
// @Summary Bulk create multiple data points
// @Description Create multiple data points in a single request
// @Tags data
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param data body []data.CreateDataInput true "Array of data points"
// @Success 201 {object} data.BulkCreateResponse "Data points created"
// @Failure 400 {object} map[string]string "Invalid input"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/v1/data/bulk [post]
func (h *DataHandler) BulkCreateData(c *gin.Context) {
	var inputs []*data.CreateDataInput
	if err := c.ShouldBindJSON(&inputs); err != nil {
		c.Error(errors.NewBadRequestError(err.Error()))
		return
	}

	response, err := h.dataService.BulkCreateData(c.Request.Context(), inputs)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, response)
}

// GetDataByDevice godoc
// @Summary Get data points for a device
// @Description Get data points for a specific device with pagination and filtering
// @Tags data
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param device_uuid path string true "Device UUID" format(uuid)
// @Param limit query int false "Limit results (default: 50, max: 1000)"
// @Param offset query int false "Offset results (default: 0)"
// @Param order_by query string false "Order by field (default: timestamp)"
// @Param order_desc query bool false "Order descending (default: true)"
// @Param start_time query string false "Start time (ISO 8601 format)"
// @Param end_time query string false "End time (ISO 8601 format)"
// @Success 200 {object} data.ListResponse "Data points retrieved"
// @Failure 400 {object} map[string]string "Invalid parameters"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Device not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/v1/data/device/{device_uuid} [get]
func (h *DataHandler) GetDataByDevice(c *gin.Context) {
	deviceUUID := c.Param("device_uuid")
	if deviceUUID == "" {
		c.Error(errors.NewBadRequestError("device_uuid parameter is required"))
		return
	}

	// Parse query parameters
	opts := &data.QueryOptions{
		Limit:     50,
		Offset:    0,
		OrderBy:   "timestamp",
		OrderDesc: true,
	}

	if limit := c.Query("limit"); limit != "" {
		if val, err := strconv.Atoi(limit); err == nil && val > 0 {
			opts.Limit = val
		}
	}

	if offset := c.Query("offset"); offset != "" {
		if val, err := strconv.Atoi(offset); err == nil && val >= 0 {
			opts.Offset = val
		}
	}

	if orderBy := c.Query("order_by"); orderBy != "" {
		opts.OrderBy = orderBy
	}

	if orderDesc := c.Query("order_desc"); orderDesc != "" {
		if val, err := strconv.ParseBool(orderDesc); err == nil {
			opts.OrderDesc = val
		}
	}

	if startTime := c.Query("start_time"); startTime != "" {
		if t, err := time.Parse(time.RFC3339, startTime); err == nil {
			opts.StartTime = &t
		}
	}

	if endTime := c.Query("end_time"); endTime != "" {
		if t, err := time.Parse(time.RFC3339, endTime); err == nil {
			opts.EndTime = &t
		}
	}

	response, err := h.dataService.GetDataByDevice(c.Request.Context(), deviceUUID, opts)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetLatestData godoc
// @Summary Get latest data for a device
// @Description Get the most recent data point for a specific device
// @Tags data
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param device_uuid path string true "Device UUID" format(uuid)
// @Success 200 {object} models.Data "Latest data point"
// @Failure 400 {object} map[string]string "Invalid UUID"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Device or data not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/v1/data/device/{device_uuid}/latest [get]
func (h *DataHandler) GetLatestData(c *gin.Context) {
	deviceUUID := c.Param("device_uuid")
	if deviceUUID == "" {
		c.Error(errors.NewBadRequestError("device_uuid parameter is required"))
		return
	}

	dataPoint, err := h.dataService.GetLatestData(c.Request.Context(), deviceUUID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, dataPoint)
}

// GetDataStats godoc
// @Summary Get statistics for device data
// @Description Get statistical information about data points for a device
// @Tags data
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param device_uuid path string true "Device UUID" format(uuid)
// @Param start_time query string false "Start time (ISO 8601 format)"
// @Param end_time query string false "End time (ISO 8601 format)"
// @Success 200 {object} data.StatsResponse "Data statistics"
// @Failure 400 {object} map[string]string "Invalid parameters"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 404 {object} map[string]string "Device not found"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/v1/data/device/{device_uuid}/stats [get]
func (h *DataHandler) GetDataStats(c *gin.Context) {
	deviceUUID := c.Param("device_uuid")
	if deviceUUID == "" {
		c.Error(errors.NewBadRequestError("device_uuid parameter is required"))
		return
	}

	var startTime, endTime *time.Time

	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		parsedTime, err := time.Parse(time.RFC3339, startTimeStr)
		if err != nil {
			c.Error(errors.NewBadRequestError("invalid start_time format"))
			return
		}
		startTime = &parsedTime
	}

	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		parsedTime, err := time.Parse(time.RFC3339, endTimeStr)
		if err != nil {
			c.Error(errors.NewBadRequestError("invalid end_time format"))
			return
		}
		endTime = &parsedTime
	}

	stats, err := h.dataService.GetDataStats(c.Request.Context(), deviceUUID, startTime, endTime)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, stats)
}

// PurgeOldData godoc
// @Summary Purge old data points
// @Description Delete data points older than the specified time
// @Tags data
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param device_uuid query string false "Device UUID (optional)" format(uuid)
// @Param older_than query string true "Delete data older than this time (ISO 8601 format)"
// @Success 200 {object} map[string]interface{} "Purge results"
// @Failure 400 {object} map[string]string "Invalid parameters"
// @Failure 401 {object} map[string]string "Unauthorized"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/v1/data/purge [post]
func (h *DataHandler) PurgeOldData(c *gin.Context) {
	deviceUUID := c.Query("device_uuid")

	olderThanStr := c.Query("older_than")
	if olderThanStr == "" {
		c.Error(errors.NewBadRequestError("older_than parameter is required"))
		return
	}

	olderThan, err := time.Parse(time.RFC3339, olderThanStr)
	if err != nil {
		c.Error(errors.NewBadRequestError("invalid older_than date format, use ISO 8601"))
		return
	}

	count, err := h.dataService.PurgeOldData(c.Request.Context(), deviceUUID, olderThan)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"deleted_count": count,
		"message":       "Data points successfully purged",
	})
}

// SubmitData godoc
// @Summary Submit data from device
// @Description Submit sensor data from an IoT device using API key authentication
// @Tags data
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param X-API-Key header string true "Device API Key"
// @Param data body data.CreateDataInput true "Sensor data"
// @Success 201 {object} models.Data "Data submitted successfully"
// @Failure 400 {object} map[string]string "Invalid input"
// @Failure 401 {object} map[string]string "Invalid API key"
// @Failure 500 {object} map[string]string "Internal server error"
// @Router /api/v1/data/submit [post]
func (h *DataHandler) SubmitData(c *gin.Context) {
	// Get device UUID from context (set by API key middleware)
	deviceUUID, exists := c.Get("device_uuid")
	if !exists {
		c.Error(errors.NewUnauthorizedError("device not authenticated"))
		return
	}

	var input data.CreateDataInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.Error(errors.NewBadRequestError(err.Error()))
		return
	}

	// Override device UUID with the authenticated device's UUID
	input.DeviceUUID = deviceUUID.(string)

	dataPoint, err := h.dataService.CreateData(c.Request.Context(), &input)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Data submitted successfully",
		"data":    dataPoint,
	})
}
