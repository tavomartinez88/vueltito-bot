package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Chat struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	ChatID    int64              `bson:"chat_id"`
	Type      string             `bson:"type"`
	Title     string             `bson:"title,omitempty"`
	UserName  string             `bson:"username,omitempty"`
	FirstSeen time.Time          `bson:"first_seen"`
	LastSeen  time.Time          `bson:"last_seen"`
}

type Cycle struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	ChatID    int64              `bson:"chat_id"`
	StartDate time.Time          `bson:"start_date"`
	EndDate   *time.Time         `bson:"end_date,omitempty"`
	Active    bool               `bson:"active"`
}

type Transaction struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	CycleID   primitive.ObjectID `bson:"cycle_id"`
	UserID    int64              `bson:"user_id"`
	UserName  string             `bson:"user_name"`
	Amount    float64            `bson:"amount"`
	Category  string             `bson:"category"`
	Note      string             `bson:"note"`
	ChatID    int64              `bson:"chat_id"`
	Timestamp time.Time          `bson:"timestamp"`
}

// for cache repeated classifications
// usefully to evict use token in openAI

type CategoryCache struct {
	ID       primitive.ObjectID `bson:"_id,omitempty"`
	TextKey  string             `bson:"text_key"`
	Category string             `bson:"category"`
	Created  time.Time          `bson:"created_at"`
}
