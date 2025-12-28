-- Create "schedules" table
CREATE TABLE "schedules" (
  "id" text NOT NULL DEFAULT generate_prefixed_random_id('schedule-'::text),
  "workflow" text NOT NULL,
  "version" integer NOT NULL DEFAULT 0,
  "name" text NOT NULL,
  "description" text NULL,
  "cron_expr" text NOT NULL,
  "paused" boolean NOT NULL DEFAULT false,
  "start_delay" integer NULL DEFAULT 0,
  "scheduled_start_time" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "scheduled_end_time" timestamp NULL,
  "input" jsonb NULL DEFAULT '{}',
  "idempotency_key" text NULL,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("id"),
  CONSTRAINT "schedules_workflow_name_key" UNIQUE ("workflow", "name")
);

-- Create "cron_execution_locks" table
CREATE TABLE "cron_execution_locks" (
  "id" serial NOT NULL,
  "schedule_id" text NOT NULL,
  "execution_time" timestamp NOT NULL,
  "instance_id" character varying(255) NOT NULL,
  "locked_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "expires_at" timestamp NOT NULL,
  PRIMARY KEY ("id"),
  CONSTRAINT "cron_execution_locks_schedule_id_execution_time_key" UNIQUE ("schedule_id", "execution_time"),
  CONSTRAINT "cron_execution_locks_schedule_id_fkey" FOREIGN KEY ("schedule_id") REFERENCES "schedules" ("id") ON UPDATE NO ACTION ON DELETE CASCADE
);