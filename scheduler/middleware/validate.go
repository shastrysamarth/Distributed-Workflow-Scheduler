package middleware

import (
	"context"
	"fmt"
	"net/http"

	"ai.intual.scheduler/conn"
	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog/log"
)

// ValidateSchedule validates that a schedule exists and is accessible
func ValidateSchedule(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		log.Trace().Interface("context", c).Msg("Started ValidateSchedule middleware")

		scheduleID := c.Param("schedule_id")
		if scheduleID == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Schedule ID is required"})
		}

		// Check if the schedule exists
		schedule, err := conn.Queries.GetScheduleById(context.Background(), scheduleID)
		if err != nil {
			log.Error().Err(err).Str("schedule_id", scheduleID).Msg("Failed to validate schedule")
			return c.JSON(http.StatusNotFound, map[string]string{
				"error": fmt.Sprintf("Schedule with id \"%s\" not found", scheduleID),
			})
		}

		// Store the schedule in the context for use in handlers
		c.Set("schedule", schedule)

		return next(c)
	}
}
