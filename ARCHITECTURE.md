# Architecture

## Abstract

**Scheduler** is a microservice spun up per tenant. It handles workflow scheduling and executions via Quartz Scheduler standard cron jobs. Since schedulers cannot support traditionaly blue-green deployment or even traditional redundancy at infrastructure level, this service implements an atomic locking system to prevent duplicate scheduling and executions in a multi-instance cluster.

## Basic Overview

In the event of migration or version update on production services, a scheduler instance cannot be duplicated since schedules are unique executions in a given window.

**Scheduler** utilizes Postgres' atomic record insertions to simulate a mutex lock. When a schedule is triggered (say for example every 10 seconds), it will attempt to create a new `cron_execution` record. It will contain the unique constraint of `(schedule_id, execution_time)`. If another instance running at the same time, attempts to execute that same schedule, it will run into a conflict, and Postgres will pick the first to arrive and allow it to retreive the new created record, while the other query fails at call level.

This allows each instance - when spun up - to immediately load all active schedules stored inside the database, and kick off all cron jobs concurrently. So even when another instance is spun up and all active schedules start, since every schedule executions has to record an execution, conflicting insertions will force all but one instance to skip execution, ensuring idempotency among every schedule.

Consequently, this method ensures 0 downtime among instance hand-offs during migration or versioning. Additionally, this method can theoretically handle an infinite amount of concurrent scheduling with little to no latency in between any of the jobs (as opposed to other methods like a sweeper thread and execution orchestrator).

The only true requirment of this architecture is a background cleanup task which regularly flushes all `cron_execution` records after an arbitrary amount of time, to prevent database bloat. Once each execution record is made, it is never referenced again since each execution is uniquely tied to `execution_time`. Thus, there is no real use for any of those locks to exist after (at max) 1 hour.