package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// Task defines the task model.
type Task struct {
	ID           uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primary_key"`
	UserID       uuid.UUID      `gorm:"type:uuid;not null"`
	Title        string         `gorm:"type:varchar(255);not null;index"`
	Description  string         `gorm:"type:text"`
	Status       string         `gorm:"type:varchar(20);default:'todo';index"`
	Priority     string         `gorm:"type:varchar(20);default:'medium';index"`
	DueDate      *time.Time     `gorm:"index"`
	Tags         datatypes.JSON `gorm:"type:jsonb"`
	AIGenerated  bool           `gorm:"default:false"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	User         User `gorm:"foreignKey:UserID"`
}

// TaskFilters defines the filter parameters for searching tasks.
type TaskFilters struct {
	Status    []string   `json:"status"`
	Priority  []string   `json:"priority"`
	StartDate *time.Time `json:"start_date"`
	EndDate   *time.Time `json:"end_date"`
	Keywords  string     `json:"keywords"`
}