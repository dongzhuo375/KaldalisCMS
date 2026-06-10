package entity

import "time"

// RiskLevel defines the severity/risk of an audit event.
type RiskLevel string

const (
	RiskLow      RiskLevel = "LOW"      // Routine administrative changes
	RiskMedium   RiskLevel = "MEDIUM"   // Standard content lifecycle events
	RiskHigh     RiskLevel = "HIGH"     // Sensitive operations
	RiskCritical RiskLevel = "CRITICAL" // Destructive or highly anomalous actions
)

// AuditEvent represents a highly structured security and compliance tracing log.
type AuditEvent struct {
	ID           uint
	EventID      string // Globally unique identifier (UUID)
	OccurredAt   time.Time
	ActorID      *uint  // Identifier of the user performing the action
	Action       string // Action descriptor
	ResourceType string // The business domain model being operated on
	ResourceID   string // Representation of the resource's primary key
	Result       string // Outcome descriptor
	RiskLevel    RiskLevel
	Meta         map[string]any // JSON payload capturing state diffs
	RequestID    string         // Correlates with observability operational log
	IP           string         // Client network origin
}

// OutboxMessage serves as the persistence entity for the Transactional Outbox pattern.
type OutboxMessage struct {
	ID         uint
	Topic      string // The logical queue/topic name
	Payload    []byte // Serialized event content
	Status     string // Delivery state: PENDING, PROCESSED, FAILED
	RetryCount int    // Tracks failed delivery attempts
	LastError  string // Retains error message from consumer
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

const (
	OutboxStatusPending   = "PENDING"
	OutboxStatusProcessed = "PROCESSED"
	OutboxStatusFailed    = "FAILED"
	TopicAuditLog         = "audit_log"
)
