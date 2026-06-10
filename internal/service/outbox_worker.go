package service

import (
	"KaldalisCMS/internal/core"
	"KaldalisCMS/internal/core/entity"
	"context"
	"encoding/json"
	"log"
	"time"
)

// OutboxWorker implements the "Pull and Sink" side of the Transactional Outbox pattern.
type OutboxWorker struct {
	outboxRepo core.OutboxRepository
	auditRepo  core.AuditRepository
	txMgr      core.TransactionManager
	batchSize  int
}

// NewOutboxWorker creates an outbox background worker.
func NewOutboxWorker(outboxRepo core.OutboxRepository, auditRepo core.AuditRepository, txMgr core.TransactionManager, batchSize int) *OutboxWorker {
	if batchSize <= 0 {
		batchSize = 100
	}
	return &OutboxWorker{
		outboxRepo: outboxRepo,
		auditRepo:  auditRepo,
		txMgr:      txMgr,
		batchSize:  batchSize,
	}
}

// ProcessPending fetches pending outbox messages and processes them inside a single transaction.
// The transaction ensures that FOR UPDATE SKIP LOCKED holds the row lock, and that
// CreateBatch and MarkProcessed either both succeed or both roll back.
func (w *OutboxWorker) ProcessPending(ctx context.Context) error {
	return w.txMgr.Do(ctx, func(tx any) error {
		txOutbox := w.outboxRepo.WithTx(tx)
		txAudit := w.auditRepo.WithTx(tx)

		msgs, err := txOutbox.FetchPending(ctx, w.batchSize)
		if err != nil {
			return err
		}
		if len(msgs) == 0 {
			return nil
		}
		var processedIDs []uint
		var auditEvents []*entity.AuditEvent
		for _, msg := range msgs {
			if msg.Topic == entity.TopicAuditLog {
				var event entity.AuditEvent
				if err := json.Unmarshal(msg.Payload, &event); err != nil {
					log.Printf("[OutboxWorker] Failed to unmarshal audit event ID=%d: %v", msg.ID, err)
					_ = txOutbox.MarkFailed(ctx, msg.ID, err.Error())
					continue
				}
				auditEvents = append(auditEvents, &event)
				processedIDs = append(processedIDs, msg.ID)
			} else {
				processedIDs = append(processedIDs, msg.ID)
			}
		}
		if len(auditEvents) > 0 {
			if err := txAudit.CreateBatch(ctx, auditEvents); err != nil {
				log.Printf("[OutboxWorker] Failed to batch insert audit events: %v", err)
				return err
			}
		}
		if len(processedIDs) > 0 {
			if err := txOutbox.MarkProcessed(ctx, processedIDs); err != nil {
				log.Printf("[OutboxWorker] Failed to mark messages as processed: %v", err)
				return err
			}
		}
		return nil
	})
}

// Start spawns a background goroutine to execute the worker periodically.
func (w *OutboxWorker) Start(ctx context.Context, interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := w.ProcessPending(ctx); err != nil {
					log.Printf("[OutboxWorker] Error processing pending outbox messages: %v", err)
				}
			}
		}
	}()
}
