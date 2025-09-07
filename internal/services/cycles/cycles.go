package cycles

import (
	"context"
	"fmt"
	"time"
	"vueltito-bot/internal/helpers/logger"
	"vueltito-bot/pkg/models"

	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Cycles interface {
	StartCycle(chatID int64, start time.Time) (*models.Cycle, error)
	GetActiveCycle(chatID int64) (*models.Cycle, error)
	CloseCycle(chatID int64, end time.Time) (*models.Cycle, error)
}

type cycles struct {
	Timeout    int
	cyclesColl *mongo.Collection
}

func NewCycles(timeout int, cyclesColl *mongo.Collection) Cycles {
	return &cycles{
		Timeout:    timeout,
		cyclesColl: cyclesColl,
	}
}

func (c *cycles) StartCycle(chatID int64, start time.Time) (*models.Cycle, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()

	// Close cycle previous if already exist
	if _, err := c.cyclesColl.UpdateOne(ctx,
		bson.M{"chat_id": chatID, "active": true},
		bson.M{"$set": bson.M{"active": false, "end_date": start}},
	); err != nil {
		logger.Log.WithFields(log.Fields{
			"cause": fmt.Sprintf("error to close cycle previous for chatID: %+v", chatID),
		}).Error(err)
	}

	cycle := models.Cycle{ChatID: chatID, StartDate: start, Active: true}
	res, err := c.cyclesColl.InsertOne(ctx, cycle)
	if err != nil {
		logger.Log.WithFields(log.Fields{
			"created_at": cycle.StartDate,
			"active":     cycle.Active,
			"cause":      fmt.Sprintf("error to start for chatID: %+v", cycle.ChatID),
		}).Error(err)
		return nil, err
	}
	cycle.ID = res.InsertedID.(primitive.ObjectID)
	return &cycle, nil
}

func (c *cycles) GetActiveCycle(chatID int64) (*models.Cycle, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var cycle models.Cycle
	err := c.cyclesColl.FindOne(ctx, bson.M{"chat_id": chatID, "active": true}).Decode(&c)
	if err != nil {
		logger.Log.WithFields(log.Fields{
			"cause": fmt.Sprintf("error to get active cycle for chatID: %+v", cycle.ChatID),
		}).Error(err)
		return nil, err
	}
	return &cycle, nil
}

func (c *cycles) CloseCycle(chatID int64, end time.Time) (*models.Cycle, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()
	var cycle models.Cycle
	err := c.cyclesColl.FindOneAndUpdate(ctx,
		bson.M{"chat_id": chatID, "active": true},
		bson.M{"$set": bson.M{"active": false, "end_date": end}},
	).Decode(&c)
	if err != nil {
		logger.Log.WithFields(log.Fields{
			"cause": fmt.Sprintf("error to close active cycle for chatID: %+v", cycle.ChatID),
		}).Error(err)
		return nil, err
	}
	return &cycle, nil
}
