package handlers

import (
	"net/http"
	"strconv"

	"9itchi-schedule-api/models"
	"9itchi-schedule-api/models/api"
	"9itchi-schedule-api/services"

	"github.com/gin-gonic/gin"
)

// CreateTask: POST /internal/schedules (internal) register a task (e.g. scheduled email).
func CreateTask(svc services.ScheduleService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req api.CreateTaskRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			models.FormatError(c, &models.ApiError{Code: http.StatusBadRequest, Error: err})
			return
		}
		result, apiErr := svc.CreateTask(c.Request.Context(), req)
		if apiErr != nil {
			models.FormatError(c, apiErr)
			return
		}
		c.JSON(http.StatusCreated, result)
	}
}

// CancelTask: DELETE /internal/schedules/:id (internal) cancel a task.
func CancelTask(svc services.ScheduleService) gin.HandlerFunc {
	return func(c *gin.Context) {
		result, apiErr := svc.CancelTask(c.Request.Context(), c.Param("id"))
		if apiErr != nil {
			models.FormatError(c, apiErr)
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

// ListTasks: GET /admin/schedules (admin) task queue state.
func ListTasks(svc services.ScheduleService) gin.HandlerFunc {
	return func(c *gin.Context) {
		page, err := queryInt(c, "page")
		if err != nil {
			models.FormatError(c, &models.ApiError{Code: http.StatusBadRequest, Error: err})
			return
		}
		pageSize, err := queryInt(c, "page_size")
		if err != nil {
			models.FormatError(c, &models.ApiError{Code: http.StatusBadRequest, Error: err})
			return
		}
		result, apiErr := svc.ListTasks(c.Request.Context(), api.ListTasksQuery{
			Status: c.Query("status"), Page: page, PageSize: pageSize,
		})
		if apiErr != nil {
			models.FormatError(c, apiErr)
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

// RunScraper: POST /admin/scrapers/:source/run (admin) trigger an aggregation source now.
func RunScraper(svc services.ScheduleService) gin.HandlerFunc {
	return func(c *gin.Context) {
		result, apiErr := svc.RunScraper(c.Request.Context(), c.Param("source"))
		if apiErr != nil {
			models.FormatError(c, apiErr)
			return
		}
		c.JSON(http.StatusAccepted, result)
	}
}

func queryInt(c *gin.Context, key string) (int, error) {
	value := c.Query(key)
	if value == "" {
		return 0, nil
	}
	return strconv.Atoi(value)
}
