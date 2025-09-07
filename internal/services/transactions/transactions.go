package transactions

import (
	"context"
	"time"
	"vueltito-bot/internal/helpers/logger"
	"vueltito-bot/pkg/models"

	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type (
	Transactions interface {
		SaveTransaction(tx models.Transaction) error
		GetSummary(chatID int64, cycleID primitive.ObjectID) (map[string]float64, float64, error)
	}

	transactions struct {
		Timeout          int
		transactionsColl *mongo.Collection
	}
)

func NewTransactions(timeout int, transactionsColl *mongo.Collection) Transactions {
	return &transactions{
		Timeout:          timeout,
		transactionsColl: transactionsColl,
	}
}

func (t *transactions) SaveTransaction(tx models.Transaction) error {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	if _, err := t.transactionsColl.InsertOne(ctx, tx); err != nil {
		logger.Log.WithFields(log.Fields{
			"transaction": tx,
		}).Error(err)
		return err
	}
	return nil
}

func (t *transactions) GetSummary(chatID int64, cycleID primitive.ObjectID) (map[string]float64, float64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	match := bson.D{{Key: "chat_id", Value: chatID}, {Key: "cycle_id", Value: cycleID}}
	group := bson.D{{Key: "_id", Value: "$category"}, {Key: "total", Value: bson.D{{Key: "$sum", Value: "$amount"}}}}

	cursor, err := t.transactionsColl.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{{Key: "$group", Value: group}},
	})
	if err != nil {
		logger.Log.WithFields(log.Fields{
			"match": match,
			"group": group,
			"cause": "fail to execute aggregate function",
		}).Error(err)
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	summary := make(map[string]float64)
	total := 0.0
	for cursor.Next(ctx) {
		var r struct {
			Category string  `bson:"_id"`
			Total    float64 `bson:"total"`
		}
		if err := cursor.Decode(&r); err != nil {
			logger.Log.WithFields(log.Fields{
				"cause": "fail to execute decode",
			}).Error(err)
			return nil, 0, err
		}
		summary[r.Category] = r.Total
		total += r.Total
	}
	return summary, total, nil
}
