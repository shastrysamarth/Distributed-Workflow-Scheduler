package shared

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"ai.intual.scheduler/gen"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/robfig/cron/v3"
	"github.com/rs/zerolog"
)

// CronScheduler manages all cron-based scheduled workflows
type CronScheduler struct {
	cron       *cron.Cron
	db         *pgxpool.Pool
	queries    *gen.Queries
	logger     zerolog.Logger
	entries    map[string]cron.EntryID // Maps schedule ID to cron entry ID
	isRunning  bool
	instanceID string
}

// NewCronScheduler creates a new cron scheduler instance
func NewCronScheduler(db *pgxpool.Pool, queries *gen.Queries, logger zerolog.Logger, instanceID string) *CronScheduler {
	// Create a cron scheduler with seconds precision
	c := cron.New(cron.WithSeconds())

	scheduler := &CronScheduler{
		cron:       c,
		db:         db,
		queries:    queries,
		logger:     logger,
		entries:    make(map[string]cron.EntryID),
		instanceID: instanceID,
	}

	return scheduler
}

// Start initializes and starts the cron scheduler
func (cs *CronScheduler) Start() error {
	cs.logger.Info().Msg("Starting cron scheduler...")

	// Start the cron scheduler
	cs.cron.Start()
	cs.isRunning = true

	// Start background cleanup routine for expired locks
	go cs.cleanupLocks()

	// Load all active schedules from the database
	if err := cs.loadActiveSchedules(); err != nil {
		cs.logger.Error().Err(err).Msg("Failed to load active schedules")
		return err
	}

	cs.logger.Info().Msg("Cron scheduler started successfully")
	return nil
}

// Stop stops the cron scheduler
func (cs *CronScheduler) Stop() {
	cs.logger.Info().Msg("Stopping cron scheduler...")
	cs.cron.Stop()
	cs.isRunning = false
}

// loadActiveSchedules loads all active schedules from the database and adds them to the cron scheduler
func (cs *CronScheduler) loadActiveSchedules() error {
	ctx := context.Background()

	// Get all active schedules (not paused)
	schedules, err := cs.queries.ListActiveSchedules(ctx, gen.ListActiveSchedulesParams{
		Limit:  1000, // Adjust limit as needed
		Offset: 0,
	})
	if err != nil {
		return fmt.Errorf("failed to load active schedules: %w", err)
	}

	cs.logger.Info().Int("count", len(schedules)).Msg("Loading active schedules")

	for _, schedule := range schedules {
		if err := cs.AddSchedule(schedule); err != nil {
			cs.logger.Error().Err(err).Str("schedule_id", schedule.ID).Msg("Failed to add schedule to cron")
			continue
		}
	}

	return nil
}

// addSchedule adds a single schedule to the cron scheduler
func (cs *CronScheduler) AddSchedule(schedule gen.Schedule) error {
	// Parse the cron expression
	specParser := cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
	cronSchedule, err := specParser.Parse(schedule.CronExpr)
	if err != nil {
		return fmt.Errorf("invalid cron expression '%s': %w", schedule.CronExpr, err)
	}

	// Create a function that will be executed when the cron triggers
	job := cron.FuncJob(func() { cs.executeWorkflow(schedule) })

	// Add the job to the cron scheduler
	entryID := cs.cron.Schedule(cronSchedule, job)

	// Store the mapping of schedule ID to cron entry ID
	cs.entries[schedule.ID] = entryID

	cs.logger.Info().
		Str("schedule_id", schedule.ID).
		Str("workflow", schedule.Workflow).
		Str("cron_expr", schedule.CronExpr).
		Msg("Added schedule to cron")

	return nil
}

// RemoveSchedule removes a schedule from the cron scheduler
func (cs *CronScheduler) RemoveSchedule(scheduleID string) error {
	entryID, exists := cs.entries[scheduleID]
	if !exists {
		return fmt.Errorf("schedule %s not found in cron scheduler", scheduleID)
	}

	// Remove the entry from cron
	cs.cron.Remove(entryID)

	// Remove from our tracking map
	delete(cs.entries, scheduleID)

	cs.logger.Info().Str("schedule_id", scheduleID).Msg("Removed schedule from cron")
	return nil
}

// UpdateSchedule updates an existing schedule in the cron scheduler
func (cs *CronScheduler) UpdateSchedule(schedule gen.Schedule) error {
	// Remove the old schedule if it exists
	if err := cs.RemoveSchedule(schedule.ID); err != nil {
		cs.logger.Warn().Err(err).Str("schedule_id", schedule.ID).Msg("Failed to remove old schedule")
	}

	// Only add the schedule back if it's not paused
	if !schedule.Paused {
		return cs.AddSchedule(schedule)
	}

	cs.logger.Info().
		Str("schedule_id", schedule.ID).
		Msg("Schedule is paused, not adding to cron scheduler")

	return nil
}

// PauseSchedule pauses a specific schedule by ID
func (cs *CronScheduler) PauseSchedule(scheduleID string) error {
	entryID, exists := cs.entries[scheduleID]
	if !exists {
		return fmt.Errorf("schedule %s not found in cron scheduler", scheduleID)
	}

	// Remove the entry from cron
	cs.cron.Remove(entryID)

	// Remove from our tracking map
	delete(cs.entries, scheduleID)

	cs.logger.Info().Str("schedule_id", scheduleID).Msg("Schedule paused in cron scheduler")
	return nil
}

// ResumeSchedule resumes a specific schedule by ID
func (cs *CronScheduler) ResumeSchedule(scheduleID string) error {
	_, exists := cs.entries[scheduleID]
	if exists {
		return fmt.Errorf("schedule %s already running", scheduleID)
	}

	// Get the schedule from the database
	ctx := context.Background()
	schedule, err := cs.queries.GetScheduleById(ctx, scheduleID)
	if err != nil {
		return fmt.Errorf("failed to get schedule %s from database: %w", scheduleID, err)
	}

	// Add the schedule back to the cron scheduler
	cs.logger.Info().Str("schedule_id", scheduleID).Msg("Schedule resumed in cron scheduler")
	return cs.AddSchedule(schedule)
}

// RefreshSchedules reloads all schedules from the database
func (cs *CronScheduler) RefreshSchedules() error {
	cs.logger.Info().Msg("Refreshing schedules")

	// Stop the current cron scheduler
	cs.cron.Stop()

	// Clear existing entries
	cs.entries = make(map[string]cron.EntryID)

	// Create a new cron scheduler
	cs.cron = cron.New(cron.WithSeconds())

	// Start the new scheduler
	cs.cron.Start()

	// Reload schedules
	return cs.loadActiveSchedules()
}

// ---- CRON EXECUTION LOCKS ----

// cleanupLocks runs in the background to clean up expired execution locks
func (cs *CronScheduler) cleanupLocks() {
	// Clean up every hour:
	// Technically cleanup is not needed for it to work, but
	// reducing database bloat is useful since the locks after
	// being attempted to secure, will never be attempted to be
	// picked up again since that execution window is over
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		err := cs.queries.CleanupExpiredCronLocks(ctx)
		cancel()

		if err != nil {
			cs.logger.Warn().Err(err).Msg("Failed to cleanup expired cron locks")
		} else {
			cs.logger.Trace().Msg("Cleaned expired cron locks")
		}
	}
}

// executeWorkflow handles the actual workflow execution with intelligent distributed locking
func (cs *CronScheduler) executeWorkflow(schedule gen.Schedule) {
	ctx := context.Background()

	// Check if the schedule is still active in the database
	// This ensures all instances automatically detect when a schedule is paused
	currentSchedule, err := cs.queries.GetScheduleById(ctx, schedule.ID)
	if err != nil {
		cs.logger.Error().Err(err).Str("schedule_id", schedule.ID).Msg("Failed to get current schedule state")
		return
	}

	// If the schedule is paused, remove it from this instance's cron scheduler
	if currentSchedule.Paused {
		cs.logger.Info().
			Str("schedule_id", schedule.ID).
			Str("instance_id", cs.instanceID).
			Msg("Schedule is paused, removing from local cron scheduler")

		// Remove from local cron scheduler
		if err := cs.PauseSchedule(schedule.ID); err != nil {
			cs.logger.Warn().Err(err).Str("schedule_id", schedule.ID).Msg("Failed to pause schedule locally")
		}
		return
	}

	now := time.Now()
	// Create a time window with 300ms margin for idempotency
	// This ensures that executions within 300ms of each other are considered the same
	executionTime := now.Truncate(300 * time.Millisecond)

	// Try to acquire a lock for this execution
	lock, err := cs.queries.AcquireCronExecutionLock(ctx, gen.AcquireCronExecutionLockParams{
		ScheduleID:    schedule.ID,
		ExecutionTime: pgtype.Timestamp{Time: executionTime, Valid: true},
		InstanceID:    cs.instanceID,
	})
	if err != nil {
		cs.logger.Error().Err(err).Str("schedule_id", schedule.ID).Msg("Failed to acquire execution lock")
		return
	}

	// This instance has the lock - execute the workflow
	cs.logger.Info().
		Str("schedule_id", schedule.ID).
		Str("instance_id", cs.instanceID).
		Int32("lock_id", lock.ID).
		Time("execution_time", executionTime).
		Msg("Executing workflow")

	// Execute the workflow (lock will auto-expire based on cron schedule)
	client := &http.Client{}

	// schedule.Input is already JSONB data from PostgreSQL, no need to decode
	decoded := schedule.Input

	conductorURL := os.Getenv("CONDUCTOR_SERVER_URL")
	if conductorURL == "" {
		cs.logger.Error().Msg("CONDUCTOR_SERVER_URL environment variable not set")
		return
	}

	url := fmt.Sprintf("%s/workflow/%s?version=%d", conductorURL, schedule.Workflow, schedule.Version)

	// create request with decoded body
	req, err := http.NewRequest("POST", url, bytes.NewReader(decoded))
	if err != nil {
		cs.logger.Error().Err(err).Msg("Failed to build request")
		return
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		cs.logger.Error().Err(err).Msg("Failed to send request")
		return
	}
	defer resp.Body.Close()

	// Check response
	if resp.StatusCode >= 300 {
		cs.logger.Error().Int("status", resp.StatusCode).Msg("Conductor responded with error")
	} else {
		cs.logger.Info().Int("status", resp.StatusCode).Msg("Workflow started successfully")
	}

	// Note: We don't manually release the lock here - it will be auto cleaned
	// This setup ensures insurance against instances crashing mid-migration
}
