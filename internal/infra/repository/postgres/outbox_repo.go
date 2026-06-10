package repository

import (
	"KaldalisCMS/internal/core"
	"KaldalisCMS/internal/core/entity"
	"KaldalisCMS/internal/infra/model"
	"context"

	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type outboxRepository struct {
	db *gorm.DB
}

func NewOutboxRepository(db *gorm.DB) core.OutboxRepository {
	return &outboxRepository{db: db}
}

func (r *outboxRepository) WithTx(tx any) core.OutboxRepository {
	txDB, ok := tx.(*gorm.DB)
	if !ok {
		panic("outboxRepository.WithTx: tx must be *gorm.DB")
	}
	return &outboxRepository{db: txDB}
}

func (r *outboxRepository) GetDBTracker() any {
	return r.db
}

func (r *outboxRepository) Create(ctx context.Context, msg *entity.OutboxMessage) error {
	m := &model.SystemOutbox{
		Topic:   msg.Topic,
		Payload: datatypes.JSON(msg.Payload),
		Status:  msg.Status,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	msg.ID = m.ID
	return nil
}

func (r *outboxRepository) FetchPending(ctx context.Context, limit int) ([]entity.OutboxMessage, error) {
	var models []model.SystemOutbox
	// Use FOR UPDATE SKIP LOCKED to prevent concurrent workers from fetching the same messages
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
		Where("status = ?", entity.OutboxStatusPending).
		Limit(limit).
		Find(&models).Error

	if err != nil {
		return nil, err
	}

	msgs := make([]entity.OutboxMessage, 0, len(models))
	for _, m := range models {
		msgs = append(msgs, entity.OutboxMessage{
			ID:         m.ID,
			Topic:      m.Topic,
			Payload:    []byte(m.Payload),
			Status:     m.Status,
			RetryCount: m.RetryCount,
			LastError:  m.LastError,
		})
	}
	return msgs, nil
}

func (r *outboxRepository) MarkProcessed(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}
	// Instead of keeping them, we can delete them or mark as processed. Let's delete to keep table small, or mark PROCESSED.
	// Outbox pattern usually deletes them. For debugging, we can mark processed. The spec says processed or delete.
	return r.db.WithContext(ctx).
		Model(&model.SystemOutbox{}).
		Where("id IN ?", ids).
		Update("status", entity.OutboxStatusProcessed).Error
}

func (r *outboxRepository) MarkFailed(ctx context.Context, id uint, errReason string) error {
	return r.db.WithContext(ctx).
		Model(&model.SystemOutbox{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":      entity.OutboxStatusFailed,
			"last_error":  errReason,
			"retry_count": gorm.Expr("retry_count + 1"),
		}).Error
}
