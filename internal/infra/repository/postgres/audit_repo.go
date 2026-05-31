package repository

import (
	"KaldalisCMS/internal/core"
	"KaldalisCMS/internal/core/entity"
	"KaldalisCMS/internal/infra/model"
	"context"
	"encoding/json"

	"gorm.io/gorm"
)

type auditRepository struct {
	db *gorm.DB
}

func NewAuditRepository(db *gorm.DB) core.AuditRepository {
	return &auditRepository{db: db}
}

func toAuditModel(e *entity.AuditEvent) *model.AuditEvent {
	metaJSON, _ := json.Marshal(e.Meta)
	return &model.AuditEvent{
		EventID:      e.EventID,
		OccurredAt:   e.OccurredAt,
		ActorID:      e.ActorID,
		Action:       e.Action,
		ResourceType: e.ResourceType,
		ResourceID:   e.ResourceID,
		Result:       e.Result,
		RiskLevel:    string(e.RiskLevel),
		Meta:         metaJSON,
		RequestID:    e.RequestID,
		IP:           e.IP,
	}
}

func (r *auditRepository) Create(ctx context.Context, event *entity.AuditEvent) error {
	m := toAuditModel(event)
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	event.ID = m.ID
	return nil
}

func (r *auditRepository) CreateBatch(ctx context.Context, events []*entity.AuditEvent) error {
	if len(events) == 0 {
		return nil
	}
	models := make([]*model.AuditEvent, 0, len(events))
	for _, e := range events {
		models = append(models, toAuditModel(e))
	}
	return r.db.WithContext(ctx).Create(&models).Error
}
