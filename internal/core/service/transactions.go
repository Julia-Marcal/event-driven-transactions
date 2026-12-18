package service

import (
	"context"
	"log"
	"time"

	"github.com/Julia-Marcal/event-driven-transactions/internal/core/model"
	"github.com/Julia-Marcal/event-driven-transactions/internal/events"
	"github.com/Julia-Marcal/event-driven-transactions/internal/infrastructure/mongodb"
)

type ProjectionService struct {
	Logger *log.Logger
}

func (s *ProjectionService) Log(format string, v ...interface{}) {
	if s != nil && s.Logger != nil {
		s.Logger.Printf(format, v...)
	}
}

func (s *ProjectionService) Apply(ctx context.Context, e events.TransactionCreated) error {
	if err := mongodb.ApplyTransactionCreated(ctx, e); err != nil {
		return err
	}
	s.Log("projected event=%s transaction=%s account=%s delta=%d",
		e.EventID, e.Data.TransactionID, e.Data.AccountID, e.SignedAmount())
	return nil
}

func GetBalance(ctx context.Context, accountID string) (model.Balance, error) {
	return mongodb.GetBalance(ctx, accountID)
}

func GetStatement(ctx context.Context, accountID string, from, to *time.Time) ([]model.StatementEntry, error) {
	return mongodb.ListStatement(ctx, accountID, from, to)
}
