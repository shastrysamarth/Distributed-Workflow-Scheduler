package main

import (
	"net/http"
	"os"

	"ai.intual.scheduler/conn"
	intualMiddleware "ai.intual.scheduler/middleware"
	"ai.intual.scheduler/routes"
	"ai.intual.scheduler/shared"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/rs/xid"
	"github.com/rs/zerolog"
)

func main() {
	// Setup zerolog for structured logging
	logger := zerolog.New(os.Stdout)

	// Configure log level based on environment
	logLevel := shared.GetLogLevel()
	zerolog.SetGlobalLevel(logLevel)
	logger = logger.Level(logLevel)

	logger.Info().Str("level", logLevel.String()).Msg("Log level configured")

	// Establish the postgres connection
	conn.InitDB()
	logger.Info().Msg("Established connection to database")
	defer conn.CloseDB()

	// Generate unique instance ID
	instanceID := xid.New().String()
	logger.Info().Str("instance_id", instanceID).Msg("Starting scheduler instance")

	// Initialize cron scheduler
	cronScheduler := shared.NewCronScheduler(conn.DBPool, conn.Queries, logger, instanceID)
	if err := cronScheduler.Start(); err != nil {
		logger.Error().Err(err).Msg("Failed to start cron scheduler")
		panic(err)
	}
	defer cronScheduler.Stop()
	logger.Info().Msg("Cron scheduler initialized")

	// Setup HTTP server
	e := echo.New()

	e.Pre(middleware.AddTrailingSlash())

	// Middleware
	//e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Add logger and cronScheduler to context
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Set("logger", logger)
			c.Set("cronScheduler", cronScheduler)
			return next(c)
		}
	})

	// Health check endpoint
	e.GET("/", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"status":  "healthy",
			"service": "scheduler",
		})
	})

	// Schedule routes with Clerk authentication
	schedulesGroup := e.Group("/schedules", intualMiddleware.ClerkAuthMiddleware())
	schedulesGroup.GET("/", routes.ListSchedules)
	schedulesGroup.POST("/", routes.CreateSchedule)
	schedulesGroup.GET("/active/", routes.ListActiveSchedules)
	schedulesGroup.POST("/pause-all/", routes.PauseAllSchedules)
	schedulesGroup.POST("/resume-all/", routes.ResumeAllSchedules)

	scheduleSpecificGroup := schedulesGroup.Group("/:schedule_id", intualMiddleware.ValidateSchedule)
	scheduleSpecificGroup.GET("/", routes.GetSchedule)
	scheduleSpecificGroup.PUT("/", routes.UpdateSchedule)
	scheduleSpecificGroup.POST("/pause/", routes.PauseSchedule)
	scheduleSpecificGroup.POST("/resume/", routes.ResumeSchedule)
	scheduleSpecificGroup.DELETE("/", routes.DeleteSchedule)

	// Start HTTP server
	logger.Info().Msg("Starting HTTP server on port 8084...")
	e.Logger.Fatal(e.Start(":8084"))
}
