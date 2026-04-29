package model

import (
	"time"

	"github.com/google/uuid"
)

type DbLogEntry struct {
	LogID uuid.UUID `gorm:"type:uuid;primaryKey"`

	Timestamp      time.Time `json:"timestamp"`
	Message        string    `json:"message"`
	EndPoint       string    `json:"endPoint"`
	Method         string    `json:"method"`
	ExceptionClass string    `json:"exceptionClass"`
}
