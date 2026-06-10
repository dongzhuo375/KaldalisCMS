package service

import (
	"KaldalisCMS/internal/core"
	"KaldalisCMS/internal/core/entity"
	"KaldalisCMS/internal/utils"
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"log"
	"time"
)

// auditService orchestrates the tracking of high-value business events.
// Uses Transactional Outbox pattern so audit events are sequenced inside the same RDBMS transaction boundaries.
type auditService struct {
	outboxRepo core.OutboxRepository
	auditRepo  core.AuditRepository
}

func NewAuditService(outboxRepo core.OutboxRepository, auditRepo core.AuditRepository) core.AuditService {
	return &auditService{
		outboxRepo: outboxRepo,
		auditRepo:  auditRepo,
	}
}

// RecordActionTx translates a business operation into an AuditEvent and stages it securely
// in the Transactional Outbox via the provided wrapper context (tx).
func (s *auditService) RecordActionTx(ctx context.Context, tx any, action string, resourceType string, resourceID string, result string, riskLevel entity.RiskLevel, meta map[string]any) error {
	event := s.buildEvent(ctx, action, resourceType, resourceID, result, riskLevel, meta)
	// Fallback/Fast-Path Mechanism for critical alerts
	if filterCritical(event) {
		log.Printf("[CRITICAL AUDIT ALERT] action=%s resource=%s/%s actor=%v ip=%s reqID=%s",
			event.Action, event.ResourceType, event.ResourceID, event.ActorID, event.IP, event.RequestID)
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	msg := &entity.OutboxMessage{
		Topic:   entity.TopicAuditLog,
		Payload: payload,
		Status:  entity.OutboxStatusPending,
	}
	repoTx := s.outboxRepo.WithTx(tx)
	err = repoTx.Create(ctx, msg)
	if err != nil {
		return err
	}
	return nil
}

// RecordAction persists an AuditEvent immediately, without enlisting in a broader business transaction.
func (s *auditService) RecordAction(ctx context.Context, action string, resourceType string, resourceID string, result string, riskLevel entity.RiskLevel, meta map[string]any) error {
	event := s.buildEvent(ctx, action, resourceType, resourceID, result, riskLevel, meta)
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	msg := &entity.OutboxMessage{
		Topic:   entity.TopicAuditLog,
		Payload: payload,
		Status:  entity.OutboxStatusPending,
	}
	return s.outboxRepo.Create(ctx, msg)
}

// buildEvent structurally unifies environment-aware attributes.
func (s *auditService) buildEvent(ctx context.Context, action, resourceType, resourceID, result string, riskLevel entity.RiskLevel, meta map[string]any) entity.AuditEvent {
	var actorID *uint
	if uid, ok := utils.UserIDFromContext(ctx); ok && uid != 0 {
		v := uid
		actorID = &v
	}
	reqID, _ := utils.RequestIDFromContext(ctx)
	ip, _ := utils.ClientIPFromContext(ctx)
	return entity.AuditEvent{
		EventID:      uuid.NewString(),
		OccurredAt:   time.Now(),
		ActorID:      actorID,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Result:       result,
		RiskLevel:    riskLevel,
		Meta:         meta,
		RequestID:    reqID,
		IP:           ip,
	}
}
func filterCritical(e entity.AuditEvent) bool {
	return e.RiskLevel == entity.RiskCritical
}
