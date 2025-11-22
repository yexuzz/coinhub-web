package dao

import (
	"context"
	"github.com/yexuzz/coinhub-web/pkg/transaction"
	"gorm.io/gorm"
)

type GormTransaction struct {
	db *gorm.DB
}

func NewGormTransaction(db *gorm.DB) transaction.Transaction {
	return &GormTransaction{db: db}
}

func (g *GormTransaction) Do(ctx context.Context, fn func(ctx context.Context) error) error {
	return g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := context.WithValue(ctx, "tx", tx)
		return fn(txCtx)
	})
}
