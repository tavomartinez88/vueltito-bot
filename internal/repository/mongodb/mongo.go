package mongodb

import (
	"context"

	"time"
	"vueltito-bot/internal/helpers/logger"
	database "vueltito-bot/internal/repository"

	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	_chatColletionIndex = iota
	_cyclesColletionIndex
	_transactionsColletionIndex
	_categoriesCacheColletionIndex
)

type mongoDB struct {
	Timeout  int
	MongoURL string
}

func NewDB(timeout int, mongoURL string) database.Database {
	return &mongoDB{
		Timeout:  timeout,
		MongoURL: mongoURL,
	}
}

func (m *mongoDB) InitDB(collections ...*mongo.Collection) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(m.Timeout)*time.Second)
	defer cancel()

	var err error
	mongoClient, err := mongo.Connect(ctx, options.Client().ApplyURI(m.MongoURL))
	if err != nil {
		logger.Log.WithFields(log.Fields{
			"cause": "cannot initialize database",
		}).Error(err)
		panic(err)
	}

	db := mongoClient.Database("vueltito_db")
	collections[_chatColletionIndex] = db.Collection("chats")
	collections[_cyclesColletionIndex] = db.Collection("cycles")
	collections[_transactionsColletionIndex] = db.Collection("transactions")
	collections[_categoriesCacheColletionIndex] = db.Collection("categories_cache")

	// Índexes
	if _, err = collections[_chatColletionIndex].Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "chat_id", Value: 1}}, Options: options.Index().SetUnique(true)}); err != nil {
		logger.Log.WithFields(log.Fields{
			"cause": "cannot create index for chat collection",
		}).Error(err)
		panic(err)
	}

	if _, err = collections[_cyclesColletionIndex].Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "chat_id", Value: 1}, {Key: "active", Value: 1}}},
		{Keys: bson.D{{Key: "start_date", Value: -1}}},
	}); err != nil {
		logger.Log.WithFields(log.Fields{
			"cause": "cannot create index for cycles collection",
		}).Error(err)
		panic(err)
	}

	if _, err = collections[_transactionsColletionIndex].Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "chat_id", Value: 1}, {Key: "cycle_id", Value: 1}}},
		{Keys: bson.D{{Key: "timestamp", Value: -1}}},
	}); err != nil {
		logger.Log.WithFields(log.Fields{
			"cause": "cannot create index for transactions collection",
		}).Error(err)
		panic(err)
	}

	if _, err = collections[_categoriesCacheColletionIndex].Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "text_key", Value: 1}}, Options: options.Index().SetUnique(true)}); err != nil {
		logger.Log.WithFields(log.Fields{
			"cause": "cannot create index for cache collection",
		}).Error(err)
		panic(err)
	}

}
