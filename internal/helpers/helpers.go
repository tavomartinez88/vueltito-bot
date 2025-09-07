package helpers

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"vueltito-bot/internal/helpers/logger"
	"vueltito-bot/pkg"
	"vueltito-bot/pkg/models"

	"github.com/sashabaranov/go-openai"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type (
	Helper interface {
		MustGetenv(key string) string
		NormalizeTextKey(s string) string
		ParseAddExpenseArgs(args string) (float64, string, error)
	}

	helper struct{}
)

func NewHelperEnvironment() Helper {
	return &helper{}
}

func (h *helper) MustGetenv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		logger.Log.WithFields(log.Fields{
			"missing_variable": key,
		}).Error(fmt.Sprintf("Should set the environment variable %s", key))
		panic(fmt.Sprintf("Should set the environment variable %s", key))
	}
	return v
}

func (h *helper) NormalizeTextKey(s string) string {
	// 250 chars máx; recortamos para la clave
	key := strings.ToLower(strings.TrimSpace(s))
	if len(key) > 250 {
		key = key[:250]
	}
	return key
}

func (h *helper) ParseAddExpenseArgs(args string) (float64, string, error) {
	parts := strings.SplitN(strings.TrimSpace(args), " ", 2)
	if len(parts) < 2 {
		return 0, "", errors.New("Uso: /agregar_gasto <monto> <detalle>")
	}
	amount, err := strconv.ParseFloat(strings.ReplaceAll(parts[0], ",", "."), 64)
	if err != nil {
		return 0, "", errors.New("Monto inválido")
	}
	note := strings.TrimSpace(parts[1])
	if len(note) == 0 {
		return 0, "", errors.New("Detalle requerido")
	}
	if len(note) > 250 {
		note = note[:250]
	}
	return amount, note, nil
}

// --------------------------------------------------------------------------------
// OPENAI (Classifier + Cache)
// --------------------------------------------------------------------------------
type (
	Classifier interface {
		lookupCache(note string) (string, bool)
		storeCache(note, category string)
		CategorizeExpense(note string) string
	}

	classifier struct {
		timeout   int
		cacheColl *mongo.Collection
		helper    Helper
		openIA    *openai.Client
	}
)

func NewOpenIAClient(openaiKey string, cacheColl *mongo.Collection, helper Helper, timeout int) Classifier {
	return &classifier{
		openIA:    openai.NewClient(openaiKey),
		cacheColl: cacheColl,
		helper:    helper,
		timeout:   timeout,
	}
}

func (c *classifier) lookupCache(note string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(c.timeout)*time.Second)
	defer cancel()
	key := c.helper.NormalizeTextKey(note)
	var cc models.CategoryCache

	err := c.cacheColl.FindOne(ctx, bson.M{"text_key": key}).Decode(&cc)
	if err != nil {
		logger.Log.WithFields(log.Fields{
			"note": note,
		}).Error(err)
		return "", false
	}
	return cc.Category, true
}

func (c *classifier) storeCache(note, category string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(c.timeout)*time.Second)
	defer cancel()
	key := c.helper.NormalizeTextKey(note)
	now := time.Now()
	if _, err := c.cacheColl.UpdateOne(ctx,
		bson.M{"text_key": key},
		bson.M{"$setOnInsert": bson.M{"created_at": now}, "$set": bson.M{"category": category}},
		options.Update().SetUpsert(true),
	); err != nil {
		logger.Log.WithFields(log.Fields{
			"note":       note,
			"category":   category,
			"created_at": now,
		}).Error(err)
	}
}

func (c *classifier) CategorizeExpense(note string) string {
	if cat, ok := c.lookupCache(note); ok {
		return cat
	}
	ctx := context.Background()
	prompt := "Clasifica el siguiente gasto en una sola categoría ENTRE estas opciones (responde solo una palabra exacta): " +
		strings.Join(pkg.Categories, ", ") + ".\n" +
		"Gasto: \"" + note + "\"\n" +
		"Devuelve únicamente la categoría exacta."

	resp, err := c.openIA.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: "gpt-4o-mini",
		Messages: []openai.ChatCompletionMessage{
			{Role: "system", Content: "Sos un clasificador estricto de categorías de gastos familiares."},
			{Role: "user", Content: prompt},
		},
	})
	if err != nil || len(resp.Choices) == 0 {

		if err != nil {
			logger.Log.WithFields(log.Fields{
				"note":       note,
				"model_used": "gpt-4o-mini",
				"propmt":     prompt,
			}).Error(err)
		}

		if len(resp.Choices) == 0 {
			logger.Log.WithFields(log.Fields{
				"note":       note,
				"model_used": "gpt-4o-mini",
				"propmt":     prompt,
			}).Info("choices not found")
		}

		return "otros"
	}
	cat := strings.ToLower(strings.TrimSpace(resp.Choices[0].Message.Content))

	// Validate using list of categories
	valid := slices.Contains(pkg.Categories, cat)
	if !valid {
		cat = "otros"
	}
	c.storeCache(note, cat)
	return cat
}
