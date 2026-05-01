package dto

import (
	"time"
)

type BatchProcessTargetDto struct {
	Id           int64
	JobName      string
	TargetYear   int
	TargetMonth  int
	Status       int
	StartedAt    time.Time
	FinishedAt   time.Time
	ErrorMessage *string
}
