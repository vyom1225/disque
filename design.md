# Day 2: In-Memory Queue + Worker Pipeline

## Goal

Enable the system to process jobs asynchronously from end to end.

A job submitted via the API should be picked up by a background worker and executed without blocking the client.

---

## Core Features to Build

### 1. Job Submission

* Accept job creation requests via an API endpoint
* Each request represents a unit of work
* System should acknowledge receipt immediately without waiting for execution

---

### 2. Job Queue (In-Memory)

* Maintain a temporary queue to store incoming jobs
* Queue acts as a buffer between request handling and execution
* Jobs should be stored in the order they arrive (FIFO behavior preferred)
* No persistence required, data loss on restart is acceptable

---

### 3. Asynchronous Job Processing

* Jobs should be processed in the background
* API should not block while jobs are being executed
* Processing should begin automatically once jobs enter the queue

---

### 4. Worker System

* Introduce background workers responsible for executing jobs
* Workers continuously listen for new jobs
* Each job should be picked by exactly one worker

---

### 5. Parallel Execution (Worker Pool)

* Support multiple workers running simultaneously
* Allow multiple jobs to be processed at the same time
* System should distribute jobs across available workers

---

### 6. Job Execution

* Define a basic execution flow for jobs
* Execution can be simulated (e.g., delay or simple operation)
* Each job should go through:

  * Start
  * Execution
  * Completion

---

### 7. Logging & Observability

* Log key events:

  * Job received
  * Job picked by worker
  * Job execution started
  * Job completed
* Logs should reflect parallel execution clearly

---

## Expected System Behavior

* System should handle multiple incoming job requests smoothly
* Jobs should not block each other
* Workers should process jobs concurrently
* Logs should show interleaved execution across workers

---

## Out of Scope (Day 2)

* Persistent storage (database, Redis, etc.)
* Job retries or failure handling
* Job status tracking (pending, failed, completed states)
* Rate limiting or prioritization
* Distributed workers

---

## Completion Criteria

* Jobs can be submitted successfully
* Jobs are queued and processed automatically
* Multiple jobs execute in parallel
* System demonstrates clear separation between request handling and execution

---

## Summary

This stage establishes a basic asynchronous processing pipeline using an in-memory queue and concurrent workers. The focus is on enabling parallel job execution and building a clean separation between ingestion and processing.
