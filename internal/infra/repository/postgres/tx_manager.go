package repository

import (
	"KaldalisCMS/internal/core"
	"context"
	"gorm.io/gorm"
)

// txManager implements core.TransactionManager using GORM.
// Decouples Service layer from GORM's *gorm.DB when cross-repository atomic transactions are needed.
type txManager struct {
	db *gorm.DB
}

func NewTransactionManager(db *gorm.DB) core.TransactionManager {
	return &txManager{db: db}
}

// Do executes the given function within a database transaction.
// Automatically rolls back if an error occurs.
func (tm *txManager) Do(ctx context.Context, fn func(tx any) error) error {
	return tm.db.WithContext(ctx).Transaction(func(txDB *gorm.DB) error {
		return fn(txDB)
	})
}
