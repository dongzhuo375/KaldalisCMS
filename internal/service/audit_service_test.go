package service

import (
	"context"
	"encoding/json"
	"testing"

	"KaldalisCMS/internal/core"
	"KaldalisCMS/internal/core/entity"
)

type fakeOutboxRepo struct {
	withTxFn        func(tx any) core.OutboxRepository
	createFn        func(ctx context.Context, msg *entity.OutboxMessage) error
	fetchPendingFn  func(ctx context.Context, limit int) ([]entity.OutboxMessage, error)
	markProcessedFn func(ctx context.Context, ids []uint) error
	markFailedFn    func(ctx context.Context, id uint, errReason string) error
	getDBTrackerFn  func() any
}

func (f *fakeOutboxRepo) WithTx(tx any) core.OutboxRepository {
	if f.withTxFn != nil {
		return f.withTxFn(tx)
	}
	return f
}
func (f *fakeOutboxRepo) Create(ctx context.Context, msg *entity.OutboxMessage) error {
	if f.createFn != nil {
		return f.createFn(ctx, msg)
	}
	return nil
}
func (f *fakeOutboxRepo) FetchPending(ctx context.Context, limit int) ([]entity.OutboxMessage, error) {
	if f.fetchPendingFn != nil {
		return f.fetchPendingFn(ctx, limit)
	}
	return nil, nil
}
func (f *fakeOutboxRepo) MarkProcessed(ctx context.Context, ids []uint) error {
	if f.markProcessedFn != nil {
		return f.markProcessedFn(ctx, ids)
	}
	return nil
}
func (f *fakeOutboxRepo) MarkFailed(ctx context.Context, id uint, errReason string) error {
	if f.markFailedFn != nil {
		return f.markFailedFn(ctx, id, errReason)
	}
	return nil
}
func (f *fakeOutboxRepo) GetDBTracker() any {
	if f.getDBTrackerFn != nil {
		return f.getDBTrackerFn()
	}
	return nil
}

type fakeAuditRepo struct {
	withTxFn      func(tx any) core.AuditRepository
	createFn      func(ctx context.Context, event *entity.AuditEvent) error
	createBatchFn func(ctx context.Context, events []*entity.AuditEvent) error
}

func (f *fakeAuditRepo) WithTx(tx any) core.AuditRepository {
	if f.withTxFn != nil {
		return f.withTxFn(tx)
	}
	return f
}
func (f *fakeAuditRepo) Create(ctx context.Context, event *entity.AuditEvent) error {
	if f.createFn != nil {
		return f.createFn(ctx, event)
	}
	return nil
}
func (f *fakeAuditRepo) CreateBatch(ctx context.Context, events []*entity.AuditEvent) error {
	if f.createBatchFn != nil {
		return f.createBatchFn(ctx, events)
	}
	return nil
}

func TestAuditService_RecordActionTx(t *testing.T) {
	ctx := context.Background()
	var createdMsg *entity.OutboxMessage

	mockOutbox := &fakeOutboxRepo{
		createFn: func(ctx context.Context, msg *entity.OutboxMessage) error {
			createdMsg = msg
			return nil
		},
	}
	mockAudit := &fakeAuditRepo{}

	service := NewAuditService(mockOutbox, mockAudit)

	err := service.RecordActionTx(ctx, "mock-tx", "CREATE", "post", "123", "SUCCESS", entity.RiskLow, map[string]any{"key": "val"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if createdMsg == nil {
		t.Fatal("expected outbox message to be created")
	}

	if createdMsg.Topic != entity.TopicAuditLog {
		t.Errorf("expected topic %s, got %s", entity.TopicAuditLog, createdMsg.Topic)
	}

	var event entity.AuditEvent
	if err := json.Unmarshal(createdMsg.Payload, &event); err != nil {
		t.Fatalf("failed to unmarshal payload: %v", err)
	}

	if event.Action != "CREATE" {
		t.Errorf("expected action CREATE, got %s", event.Action)
	}
}

func TestAuditService_RecordAction(t *testing.T) {
	ctx := context.Background()
	var createdMsg *entity.OutboxMessage

	mockOutbox := &fakeOutboxRepo{
		createFn: func(ctx context.Context, msg *entity.OutboxMessage) error {
			createdMsg = msg
			return nil
		},
	}

	service := NewAuditService(mockOutbox, &fakeAuditRepo{})

	err := service.RecordAction(ctx, "DELETE", "user", "456", "SUCCESS", entity.RiskCritical, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if createdMsg == nil {
		t.Fatal("expected outbox message to be created")
	}

	var event entity.AuditEvent
	if err := json.Unmarshal(createdMsg.Payload, &event); err != nil {
		t.Fatalf("failed to unmarshal payload: %v", err)
	}

	if event.Action != "DELETE" {
		t.Errorf("expected action DELETE, got %s", event.Action)
	}
	// Verify it passes critical check (logs to console natively, we just ensure no panic)
	if event.RiskLevel != entity.RiskCritical {
		t.Errorf("expected critical risk, got %s", event.RiskLevel)
	}
}
