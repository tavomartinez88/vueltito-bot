package chat

import (
	"context"
	"time"
	"vueltito-bot/internal/helpers/logger"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Chat interface {
	TrackChat(msg *tgbotapi.Message)
}

type chat struct {
	Timeout   int
	chatsColl *mongo.Collection
}

func NewChat(timeout int, chatsColl *mongo.Collection) Chat {
	return &chat{
		Timeout:   timeout,
		chatsColl: chatsColl,
	}
}

func (c *chat) TrackChat(msg *tgbotapi.Message) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(c.Timeout)*time.Second)
	defer cancel()

	filter := bson.M{"chat_id": msg.Chat.ID}
	update := bson.M{
		"$setOnInsert": bson.M{"first_seen": time.Now()},
		"$set": bson.M{
			"type":      msg.Chat.Type,
			"title":     msg.Chat.Title,
			"username":  msg.Chat.UserName,
			"last_seen": time.Now(),
		},
	}
	opts := options.Update().SetUpsert(true)

	if _, err := c.chatsColl.UpdateOne(ctx, filter, update, opts); err != nil {
		logger.Log.WithFields(log.Fields{
			"chat_id":   msg.Chat.ID,
			"type":      msg.Chat.Type,
			"title":     msg.Chat.Title,
			"username":  msg.Chat.UserName,
			"last_seen": time.Now(),
			"message":   msg,
		}).Error(err)
	}
}
