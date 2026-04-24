package models

import "time"

type JobStatus string

const (
	Pending JobStatus = "pending"
	Processing JobStatus = "processing"
	Completed JobStatus = "completed"
	Failed JobStatus = "failed"
)

type Job struct {
	ID string
	Payload string
	Status JobStatus
	Retries int
	MaxRetries int
	CreatedAt time.Time
}