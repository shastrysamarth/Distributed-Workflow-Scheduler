CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Schedules table for cron-based workflow execution
CREATE TABLE schedules (
  id TEXT PRIMARY KEY DEFAULT generate_prefixed_random_id('schedule-'),
  workflow TEXT NOT NULL,
  version INTEGER NOT NULL DEFAULT 0,

  name TEXT NOT NULL,
  description TEXT,
  cron_expr TEXT NOT NULL,
  paused BOOLEAN NOT NULL DEFAULT false,

  start_delay INTEGER DEFAULT 0,
  scheduled_start_time TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  scheduled_end_time TIMESTAMP,
  
  -- Input configuration
  input JSONB DEFAULT '{}' :: jsonb,
  
  -- Timestamps
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  
  -- Constraints
  UNIQUE(workflow, name)
);

-- Cron execution locks for idempotency (short-lived, auto-cleanup)
CREATE TABLE cron_execution_locks (
  id SERIAL PRIMARY KEY,
  schedule_id TEXT NOT NULL,
  execution_time TIMESTAMP NOT NULL,
  instance_id VARCHAR(255) NOT NULL,
  
  -- Ensure only one execution per schedule per time window
  UNIQUE(schedule_id, execution_time),
  FOREIGN KEY (schedule_id) REFERENCES schedules(id) ON DELETE CASCADE
);