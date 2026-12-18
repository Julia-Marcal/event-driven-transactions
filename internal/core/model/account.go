package model

import "time"

type Balance struct {
	AccountID string    `bson:"_id" json:"account_id"`
	Balance   int64     `bson:"balance" json:"balance"` // centavos
	UpdatedAt time.Time `bson:"updatedAt" json:"updated_at"`
}
