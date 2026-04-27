package models

import "time"

type JobStatus string

const (
	Queued JobStatus = "queued"
	Running JobStatus = "running"
	Success JobStatus = "success"
	Failed JobStatus = "failed"
)

type Job struct {
	ID string
	Payload string
	Status JobStatus
	Retries int
	MaxRetries int
	LastError string
	CreatedAt time.Time
	UpdatedAt time.Time
}