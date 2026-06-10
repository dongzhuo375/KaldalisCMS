package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"KaldalisCMS/internal/core/entity"
)

// fakeTxMgr is a minimal TransactionManager that executes the callback directly with a dummy tx value.
type fakeTxMgr struct {
	doFn func(ctx context.Context, fn func(tx any) error) error
}

func (f *fakeTxMgr) Do(ctx context.Context, fn func(tx any) error) error {
	if f.doFn != nil {
		return f.doFn(ctx, fn)
	}
	return fn("mock-tx")
}

func TestOutboxWorker_ProcessPending(t *testing.T) {
	ctx := context.Background()
	dummyTxMgr := &fakeTxMgr{}

	t.Run("success_audit_log", func(t *testing.T) {
		validEvent := entity.AuditEvent{Action: "TEST", ResourceID: "123"}
		payload, _ := json.Marshal(validEvent)

		// Set up mock responses
		mockOutbox := &fakeOutboxRepo{
			fetchPendingFn: func(ctx context.Context, limit int) ([]entity.OutboxMessage, error) {
				return []entity.OutboxMessage{
					{ID: 1, Topic: entity.TopicAuditLog, Payload: payload},
				}, nil
			},
		}

		var createdBatch []*entity.AuditEvent
		mockAudit := &fakeAuditRepo{
			createBatchFn: func(ctx context.Context, events []*entity.AuditEvent) error {
				createdBatch = events
				return nil
			},
		}

		var markedProcessed []uint
		mockOutbox.markProcessedFn = func(ctx context.Context, ids []uint) error {
			markedProcessed = ids
			return nil
		}

		worker := NewOutboxWorker(mockOutbox, mockAudit, dummyTxMgr, 10)
		err := worker.ProcessPending(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(createdBatch) != 1 {
			t.Fatalf("expected 1 audit event created, got %d", len(createdBatch))
		}
		if createdBatch[0].Action != "TEST" {
			t.Errorf("expected action TEST, got %s", createdBatch[0].Action)
		}

		if len(markedProcessed) != 1 || markedProcessed[0] != 1 {
			t.Errorf("expected to mark ID 1 as processed, got %v", markedProcessed)
		}
	})

	t.Run("unmarshal_failure", func(t *testing.T) {
		mockOutbox := &fakeOutboxRepo{
			fetchPendingFn: func(ctx context.Context, limit int) ([]entity.OutboxMessage, error) {
				return []entity.OutboxMessage{
					{ID: 2, Topic: entity.TopicAuditLog, Payload: []byte("invalid-json")},
				}, nil
			},
		}

		mockAudit := &fakeAuditRepo{}

		var markedFailedID uint
		mockOutbox.markFailedFn = func(ctx context.Context, id uint, errReason string) error {
			markedFailedID = id
			return nil
		}

		worker := NewOutboxWorker(mockOutbox, mockAudit, dummyTxMgr, 10)
		err := worker.ProcessPending(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if markedFailedID != 2 {
			t.Errorf("expected ID 2 to be marked as failed, got %d", markedFailedID)
		}
	})

	t.Run("other_topic", func(t *testing.T) {
		mockOutbox := &fakeOutboxRepo{
			fetchPendingFn: func(ctx context.Context, limit int) ([]entity.OutboxMessage, error) {
				return []entity.OutboxMessage{
					{ID: 3, Topic: "other_topic", Payload: []byte("{}")},
				}, nil
			},
		}

		var markedProcessed []uint
		mockOutbox.markProcessedFn = func(ctx context.Context, ids []uint) error {
			markedProcessed = ids
			return nil
		}

		worker := NewOutboxWorker(mockOutbox, &fakeAuditRepo{}, dummyTxMgr, 10)
		err := worker.ProcessPending(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(markedProcessed) != 1 || markedProcessed[0] != 3 {
			t.Errorf("expected ID 3 to be marked processed, got %v", markedProcessed)
		}
	})

	t.Run("batch_create_error", func(t *testing.T) {
		validEvent := entity.AuditEvent{Action: "TEST"}
		payload, _ := json.Marshal(validEvent)

		mockOutbox := &fakeOutboxRepo{
			fetchPendingFn: func(ctx context.Context, limit int) ([]entity.OutboxMessage, error) {
				return []entity.OutboxMessage{
					{ID: 4, Topic: entity.TopicAuditLog, Payload: payload},
				}, nil
			},
			markProcessedFn: func(ctx context.Context, ids []uint) error {
				t.Error("should not reach markProcessed if batch create fails")
				return nil
			},
		}

		expectedErr := errors.New("db error")
		mockAudit := &fakeAuditRepo{
			createBatchFn: func(ctx context.Context, events []*entity.AuditEvent) error {
				return expectedErr
			},
		}

		worker := NewOutboxWorker(mockOutbox, mockAudit, dummyTxMgr, 10)
		err := worker.ProcessPending(ctx)
		if err != expectedErr {
			t.Fatalf("expected error %v, got %v", expectedErr, err)
		}
	})
}

func TestOutboxWorker_StartSelect(t *testing.T) {
	// Simple test to ensure Start doesn't panic and respects context cancellation
	worker := NewOutboxWorker(&fakeOutboxRepo{}, &fakeAuditRepo{}, &fakeTxMgr{}, 10)
	ctx, cancel := context.WithCancel(context.Background())

	worker.Start(ctx, 1*time.Millisecond)
	cancel()                          // Immediate cancel, should not hang
	time.Sleep(10 * time.Millisecond) // Give goroutine time to exit
}
