package model

import "time"

// StatementEntry é uma linha do extrato, projetada de transaction.created.
type StatementEntry struct {
	TransactionID string    `bson:"_id" json:"transaction_id"`
	AccountID     string    `bson:"accountId" json:"account_id"`
	Type          string    `bson:"type" json:"type"`     // credit | debit
	Amount        int64     `bson:"amount" json:"amount"` // centavos
	OccurredAt    time.Time `bson:"occurredAt" json:"occurred_at"`
	EventID       string    `bson:"eventId" json:"-"`
}
