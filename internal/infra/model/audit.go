package model

import (
	"gorm.io/datatypes"
	"time"
)

type AuditEvent struct {
	ID           uint           `gorm:"primaryKey"`
	EventID      string         `gorm:"type:varchar(36);uniqueIndex;not null"`
	OccurredAt   time.Time      `gorm:"index;not null"`
	ActorID      *uint          `gorm:"index"`
	Action       string         `gorm:"type:varchar(100);index;not null"`
	ResourceType string         `gorm:"type:varchar(100);index;not null"`
	ResourceID   string         `gorm:"type:varchar(255);not null"`
	Result       string         `gorm:"type:varchar(50);not null"`
	RiskLevel    string         `gorm:"type:varchar(20);not null"`
	Meta         datatypes.JSON `gorm:"type:jsonb"`
	RequestID    string         `gorm:"type:varchar(255);index"`
	IP           string         `gorm:"type:varchar(45)"`
}

func (AuditEvent) TableName() string {
	return "audit_events"
}

type SystemOutbox struct {
	ID         uint           `gorm:"primaryKey"`
	Topic      string         `gorm:"type:varchar(100);index;not null"`
	Payload    datatypes.JSON `gorm:"type:jsonb;not null"`
	Status     string         `gorm:"type:varchar(20);index;not null"`
	RetryCount int            `gorm:"not null;default:0"`
	LastError  string         `gorm:"type:text"`
	CreatedAt  time.Time      `gorm:"autoCreateTime;index"`
	UpdatedAt  time.Time      `gorm:"autoUpdateTime"`
}

func (SystemOutbox) TableName() string {
	return "system_outbox"
}
