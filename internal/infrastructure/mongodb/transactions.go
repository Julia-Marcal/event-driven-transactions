package mongodb

import (
	"context"
	"errors"
	"time"

	"github.com/Julia-Marcal/event-driven-transactions/internal/core/model"
	"github.com/Julia-Marcal/event-driven-transactions/internal/events"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const database = "balance"

var (
	ErrAlreadyProcessed = errors.New("event already processed")
	ErrNotFound         = errors.New("not found")
)

func ApplyTransactionCreated(ctx context.Context, e events.TransactionCreated) error {
	return WithClient(ctx, func(client *mongo.Client) error {
		db := client.Database(database)

		session, err := client.StartSession()
		if err != nil {
			return err
		}
		defer session.EndSession(ctx)

		_, err = session.WithTransaction(ctx, func(sc mongo.SessionContext) (any, error) {
			now := time.Now().UTC()

			_, err := db.Collection("processed_events").InsertOne(sc, bson.M{
				"_id":         e.EventID,
				"eventType":   e.EventType,
				"processedAt": now,
			})
			if err != nil {
				if mongo.IsDuplicateKeyError(err) {
					return nil, ErrAlreadyProcessed
				}
				return nil, err
			}

			_, err = db.Collection("balances").UpdateOne(sc,
				bson.M{"_id": e.Data.AccountID},
				bson.M{
					"$inc": bson.M{"balance": e.SignedAmount()},
					"$set": bson.M{"updatedAt": now},
				},
				options.Update().SetUpsert(true),
			)
			if err != nil {
				return nil, err
			}

			_, err = db.Collection("statements").InsertOne(sc, model.StatementEntry{
				TransactionID: e.Data.TransactionID,
				AccountID:     e.Data.AccountID,
				Type:          e.Data.Type,
				Amount:        e.Data.Amount,
				OccurredAt:    e.Data.CreatedAt,
				EventID:       e.EventID,
			})
			return nil, err
		})
		return err
	})
}

func GetBalance(ctx context.Context, accountID string) (model.Balance, error) {
	var b model.Balance
	err := WithClient(ctx, func(client *mongo.Client) error {
		err := client.Database(database).Collection("balances").
			FindOne(ctx, bson.M{"_id": accountID}).Decode(&b)
		if errors.Is(err, mongo.ErrNoDocuments) {
			return ErrNotFound
		}
		return err
	})
	return b, err
}

func ListStatement(ctx context.Context, accountID string, from, to *time.Time) ([]model.StatementEntry, error) {
	filter := bson.M{"accountId": accountID}
	if from != nil || to != nil {
		rng := bson.M{}
		if from != nil {
			rng["$gte"] = *from
		}
		if to != nil {
			rng["$lte"] = *to
		}
		filter["occurredAt"] = rng
	}

	entries := []model.StatementEntry{}
	err := WithClient(ctx, func(client *mongo.Client) error {
		cursor, err := client.Database(database).Collection("statements").
			Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "occurredAt", Value: 1}}))
		if err != nil {
			return err
		}
		defer cursor.Close(ctx)
		return cursor.All(ctx, &entries)
	})
	return entries, err
}
