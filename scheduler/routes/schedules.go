package routes

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"ai.intual.scheduler/conn"
	"ai.intual.scheduler/gen"
	"ai.intual.scheduler/shared"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)

func ListSchedules(c echo.Context) error {
	logger := c.Get("logger").(zerolog.Logger)
	logger.Trace().Msg("Started ListSchedules handler")

	limit := 10
	offset := 0

	if limitStr := c.QueryParam("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	if offsetStr := c.QueryParam("offset"); offsetStr != "" {
		if parsedOffset, err := strconv.Atoi(offsetStr); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	totalCount, err := conn.Queries.CountSchedules(c.Request().Context())
	if err != nil {
		logger.Error().Err(err).Msg("Failed to count schedules")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error, check logs",
		})
	}

	schedules, err := conn.Queries.ListSchedules(context.Background(), gen.ListSchedulesParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		logger.Error().Err(err).Msg("Failed to list schedules")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to list schedules",
		})
	}

	if schedules == nil {
		schedules = make([]gen.Schedule, 0)
	}

	totalPages := (totalCount + int64(limit) - 1) / int64(limit)

	next := ""
	if int64(offset*limit) < totalCount {
		next = c.Request().URL.Path + "?limit=" + strconv.Itoa(limit) + "&offset=" + strconv.Itoa(offset+1)
	}

	return c.JSON(http.StatusOK, shared.PaginatedResponse{
		Pages:  totalPages,
		Next:   next,
		Result: schedules,
	})
}

func ListSchedulesByWorkflow(c echo.Context) error {
	logger := c.Get("logger").(zerolog.Logger)
	logger.Trace().Msg("Started ListSchedulesByWorkflow handler")

	workflow := c.Param("workflow")

	limit := 10
	offset := 0

	if limitStr := c.QueryParam("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	if offsetStr := c.QueryParam("offset"); offsetStr != "" {
		if parsedOffset, err := strconv.Atoi(offsetStr); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	schedules, err := conn.Queries.ListSchedulesByWorkflow(context.Background(), gen.ListSchedulesByWorkflowParams{
		Workflow: workflow,
		Limit:    int32(limit),
		Offset:   int32(offset),
	})
	if err != nil {
		logger.Error().Err(err).Msg("Failed to list schedules by workflow")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to list schedules by workflow",
		})
	}

	if schedules == nil {
		schedules = make([]gen.Schedule, 0)
	}

	return c.JSON(http.StatusOK, schedules)
}

func ListActiveSchedules(c echo.Context) error {
	logger := c.Get("logger").(zerolog.Logger)
	logger.Trace().Msg("Started ListActiveSchedules handler")

	limit := 10
	offset := 0

	if limitStr := c.QueryParam("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	if offsetStr := c.QueryParam("offset"); offsetStr != "" {
		if parsedOffset, err := strconv.Atoi(offsetStr); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	schedules, err := conn.Queries.ListActiveSchedules(context.Background(), gen.ListActiveSchedulesParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		logger.Error().Err(err).Msg("Failed to list active schedules")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Failed to list active schedules",
		})
	}

	if schedules == nil {
		schedules = make([]gen.Schedule, 0)
	}

	return c.JSON(http.StatusOK, schedules)
}

func GetSchedule(c echo.Context) error {
	logger := c.Get("logger").(zerolog.Logger)
	logger.Trace().Msg("Started GetSchedule handler")

	scheduleID := c.Param("schedule_id")

	schedule, err := conn.Queries.GetScheduleById(context.Background(), scheduleID)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to get schedule")
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Schedule not found",
		})
	}

	return c.JSON(http.StatusOK, schedule)
}

func CreateSchedule(c echo.Context) error {
	logger := c.Get("logger").(zerolog.Logger)
	logger.Trace().Msg("Started CreateSchedule handler")

	var req struct {
		Workflow           string            `json:"workflow"`
		Version            int32             `json:"version"`
		Name               string            `json:"name"`
		Description        string            `json:"description"`
		CronExpr           string            `json:"cron_expr"`
		Paused             *bool             `json:"paused,omitempty"`
		StartDelay         *int32            `json:"start_delay,omitempty"`
		ScheduledStartTime *pgtype.Timestamp `json:"scheduled_start_time,omitempty"`
		ScheduledEndTime   *pgtype.Timestamp `json:"scheduled_end_time,omitempty"`
		Input              interface{}       `json:"input"`
	}
	if err := c.Bind(&req); err != nil {
		logger.Error().Err(err).Msg("Failed to bind request body")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Set default values for optional fields
	paused := false
	if req.Paused != nil {
		paused = *req.Paused
	}

	startDelay := pgtype.Int4{Int32: 0, Valid: false}
	if req.StartDelay != nil {
		startDelay = pgtype.Int4{Int32: *req.StartDelay, Valid: true}
	}

	scheduledStartTime := pgtype.Timestamp{Time: time.Now(), Valid: true}
	if req.ScheduledStartTime != nil {
		scheduledStartTime = *req.ScheduledStartTime
	}

	scheduledEndTime := pgtype.Timestamp{Valid: false}
	if req.ScheduledEndTime != nil {
		scheduledEndTime = *req.ScheduledEndTime
	}

	// Convert input to JSONB bytes
	var inputBytes []byte
	if req.Input != nil {
		jsonBytes, err := json.Marshal(req.Input)
		if err != nil {
			logger.Error().Err(err).Msg("Failed to marshal input to JSON")
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid input format"})
		}
		inputBytes = jsonBytes
	}

	schedule, err := conn.Queries.CreateSchedule(context.Background(), gen.CreateScheduleParams{
		Workflow:           req.Workflow,
		Version:            req.Version,
		Name:               req.Name,
		Description:        pgtype.Text{String: req.Description, Valid: true},
		CronExpr:           req.CronExpr,
		Paused:             paused,
		StartDelay:         startDelay,
		ScheduledStartTime: scheduledStartTime,
		ScheduledEndTime:   scheduledEndTime,
		Input:              inputBytes,
	})
	if err != nil {
		logger.Error().Err(err).Msg("Failed to create schedule")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error, check logs",
		})
	}

	// Add the new schedule to the cron scheduler if it's not paused
	if !paused {
		cronScheduler := c.Get("cronScheduler").(*shared.CronScheduler)
		if err := cronScheduler.AddSchedule(schedule); err != nil {
			logger.Warn().Err(err).Str("schedule_id", schedule.ID).Msg("Failed to add schedule to cron scheduler")
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "Internal server error, check logs",
			})
		}
	}

	return c.JSON(http.StatusOK, schedule)
}

func UpdateSchedule(c echo.Context) error {
	logger := c.Get("logger").(zerolog.Logger)
	logger.Trace().Msg("Started UpdateSchedule handler")

	scheduleID := c.Param("schedule_id")

	var req struct {
		Workflow           *string           `json:"workflow"`
		Version            *int32            `json:"version"`
		Name               *string           `json:"name"`
		Description        *string           `json:"description"`
		CronExpr           *string           `json:"cron_expr"`
		Paused             *bool             `json:"paused"`
		StartDelay         *int32            `json:"start_delay"`
		ScheduledStartTime *pgtype.Timestamp `json:"scheduled_start_time"`
		ScheduledEndTime   *pgtype.Timestamp `json:"scheduled_end_time"`
		Input              *[]byte           `json:"input"`
	}
	if err := c.Bind(&req); err != nil {
		logger.Error().Err(err).Msg("Failed to bind request body")
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// First, get the current schedule to use as base values
	currentSchedule, err := conn.Queries.GetScheduleById(c.Request().Context(), scheduleID)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to get current schedule")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error, check logs",
		})
	}

	params := gen.UpdateScheduleParams{
		ID:                 scheduleID,
		Workflow:           currentSchedule.Workflow,
		Version:            currentSchedule.Version,
		Name:               currentSchedule.Name,
		Description:        currentSchedule.Description,
		CronExpr:           currentSchedule.CronExpr,
		Paused:             currentSchedule.Paused,
		StartDelay:         currentSchedule.StartDelay,
		ScheduledStartTime: currentSchedule.ScheduledStartTime,
		ScheduledEndTime:   currentSchedule.ScheduledEndTime,
		Input:              currentSchedule.Input,
	}

	// Only update fields that are provided in the request
	if req.Workflow != nil {
		params.Workflow = *req.Workflow
	}
	if req.Version != nil {
		params.Version = *req.Version
	}
	if req.Name != nil {
		params.Name = *req.Name
	}
	if req.Description != nil {
		params.Description = pgtype.Text{String: *req.Description, Valid: true}
	}
	if req.CronExpr != nil {
		params.CronExpr = *req.CronExpr
	}
	if req.Paused != nil {
		params.Paused = *req.Paused
	}
	if req.StartDelay != nil {
		params.StartDelay = pgtype.Int4{Int32: *req.StartDelay, Valid: true}
	}
	if req.ScheduledStartTime != nil {
		params.ScheduledStartTime = *req.ScheduledStartTime
	}
	if req.ScheduledEndTime != nil {
		params.ScheduledEndTime = *req.ScheduledEndTime
	}
	if req.Input != nil {
		params.Input = *req.Input
	}

	schedule, err := conn.Queries.UpdateSchedule(c.Request().Context(), params)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to update schedule")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error, check logs",
		})
	}

	// Update the schedule in the cron scheduler
	cronScheduler := c.Get("cronScheduler").(*shared.CronScheduler)
	if err := cronScheduler.UpdateSchedule(schedule); err != nil {
		logger.Warn().Err(err).Str("schedule_id", scheduleID).Msg("Failed to update schedule in cron scheduler")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error, check logs",
		})
	}

	return c.JSON(http.StatusOK, schedule)
}

func DeleteSchedule(c echo.Context) error {
	logger := c.Get("logger").(zerolog.Logger)
	logger.Trace().Msg("Started DeleteSchedule handler")

	scheduleID := c.Param("schedule_id")

	err := conn.Queries.DeleteSchedule(context.Background(), scheduleID)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to delete schedule")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error, check logs",
		})
	}

	// Remove the schedule from the cron scheduler
	cronScheduler := c.Get("cronScheduler").(*shared.CronScheduler)
	if err := cronScheduler.RemoveSchedule(scheduleID); err != nil {
		logger.Warn().Err(err).Str("schedule_id", scheduleID).Msg("Failed to remove schedule from cron scheduler")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error, check logs",
		})
	}

	return c.NoContent(http.StatusOK)
}

func PauseAllSchedules(c echo.Context) error {
	logger := c.Get("logger").(zerolog.Logger)
	logger.Trace().Msg("Started PauseAllSchedules handler")

	err := conn.Queries.PauseAllSchedules(context.Background())
	if err != nil {
		logger.Error().Err(err).Msg("Failed to pause all schedules")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error, check logs",
		})
	}

	// Refresh the cron scheduler to reflect the paused state
	cronScheduler := c.Get("cronScheduler").(*shared.CronScheduler)
	if err := cronScheduler.RefreshSchedules(); err != nil {
		logger.Warn().Err(err).Msg("Failed to refresh cron scheduler after pausing all schedules")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error, check logs",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "All schedules paused successfully",
	})
}

func ResumeAllSchedules(c echo.Context) error {
	logger := c.Get("logger").(zerolog.Logger)
	logger.Trace().Msg("Started ResumeAllSchedules handler")

	err := conn.Queries.ResumeAllSchedules(context.Background())
	if err != nil {
		logger.Error().Err(err).Msg("Failed to resume all schedules")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error, check logs",
		})
	}

	// Refresh the cron scheduler to reflect the resumed state
	cronScheduler := c.Get("cronScheduler").(*shared.CronScheduler)
	if err := cronScheduler.RefreshSchedules(); err != nil {
		logger.Warn().Err(err).Msg("Failed to refresh cron scheduler after resuming all schedules")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error, check logs",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "All schedules resumed successfully",
	})
}

func PauseSchedule(c echo.Context) error {
	logger := c.Get("logger").(zerolog.Logger)
	logger.Trace().Msg("Started PauseSchedule handler")

	scheduleID := c.Param("schedule_id")

	err := conn.Queries.PauseSchedule(context.Background(), scheduleID)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to pause schedule")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error, check logs",
		})
	}

	// Pause the schedule in the cron scheduler
	cronScheduler := c.Get("cronScheduler").(*shared.CronScheduler)
	if err := cronScheduler.PauseSchedule(scheduleID); err != nil {
		logger.Warn().Err(err).Msg("Failed to pause cron schedule")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error, check logs",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Schedule paused successfully",
	})
}

func ResumeSchedule(c echo.Context) error {
	logger := c.Get("logger").(zerolog.Logger)
	logger.Trace().Msg("Started ResumeSchedule handler")

	scheduleID := c.Param("schedule_id")

	err := conn.Queries.ResumeSchedule(context.Background(), scheduleID)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to resume schedule")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error, check logs",
		})
	}

	// Resume the schedule in the cron scheduler
	cronScheduler := c.Get("cronScheduler").(*shared.CronScheduler)
	if err := cronScheduler.ResumeSchedule(scheduleID); err != nil {
		logger.Warn().Err(err).Msg("Failed to resume cron schedule")
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"error": "Internal server error, check logs",
		})
	}

	return c.JSON(http.StatusOK, map[string]string{
		"message": "Schedule resumed successfully",
	})
}
