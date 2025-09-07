package config

import (
	"strconv"
	"vueltito-bot/internal/helpers"
	"vueltito-bot/internal/helpers/logger"
	database "vueltito-bot/internal/repository"
	"vueltito-bot/internal/repository/mongodb"
	"vueltito-bot/internal/services/chat"
	"vueltito-bot/internal/services/cycles"
	"vueltito-bot/internal/services/transactions"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	log "github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/mongo"
)

type (
	Config interface {
		LoadConfigBot() (*tgbotapi.BotAPI, tgbotapi.UpdateConfig)
		GetChat() chat.Chat
		GetCycles() cycles.Cycles
		GetHelper() helpers.Helper
		GetClassifier() helpers.Classifier
		GetTransactions() transactions.Transactions
	}

	config struct {
		telegramToken string
		database      database.Database
		Classifier    helpers.Classifier
		Chat          chat.Chat
		Cycles        cycles.Cycles
		Helper        helpers.Helper
		Transactions  transactions.Transactions
	}
)

const (
	_offsetMessages                 = 0
	_timeoutTelegramUpdatesMessages = 60
)

var (
	chatsColl        *mongo.Collection
	cyclesColl       *mongo.Collection
	transactionsColl *mongo.Collection
	cacheColl        *mongo.Collection
)

func NewConfig() Config {
	helper := helpers.NewHelperEnvironment()
	tmc, _ := strconv.Atoi(helper.MustGetenv("TIMEOUT_MONGODB_CONNECTION"))
	tmChat, _ := strconv.Atoi(helper.MustGetenv("TIMEOUT_CHAT"))
	tmCycles, _ := strconv.Atoi(helper.MustGetenv("TIMEOUT_CYCLES"))
	tmTransactions, _ := strconv.Atoi(helper.MustGetenv("TIMEOUT_TRANSACTIONS"))
	tmCache, _ := strconv.Atoi(helper.MustGetenv("TIMEOUT_CACHE"))
	return &config{
		telegramToken: helper.MustGetenv("TELEGRAM_TOKEN"),
		database:      mongodb.NewDB(tmc, helper.MustGetenv("MONGO_URI")),
		Classifier:    helpers.NewOpenIAClient(helper.MustGetenv("OPENAI_API_KEY"), cacheColl, helper, tmCache),
		Chat:          chat.NewChat(tmChat, chatsColl),
		Cycles:        cycles.NewCycles(tmCycles, cyclesColl),
		Helper:        helper,
		Transactions:  transactions.NewTransactions(tmTransactions, transactionsColl),
	}
}

func (c *config) LoadConfigBot() (*tgbotapi.BotAPI, tgbotapi.UpdateConfig) {
	bot, err := tgbotapi.NewBotAPI(c.telegramToken)
	if err != nil {
		logger.Log.WithFields(log.Fields{
			"error": err,
		}).Error("No se pudo autenticar el bot")
		panic(err)
	}
	log.Printf("Bot autorizado como @%s", bot.Self.UserName)

	c.database.InitDB(chatsColl, cyclesColl, transactionsColl, cacheColl)

	u := tgbotapi.NewUpdate(_offsetMessages)
	u.Timeout = _timeoutTelegramUpdatesMessages
	return bot, u
}

func (c *config) GetChat() chat.Chat {
	return c.Chat
}

func (c *config) GetCycles() cycles.Cycles {
	return c.Cycles
}

func (c *config) GetHelper() helpers.Helper {
	return c.Helper
}

func (c *config) GetClassifier() helpers.Classifier {
	return c.Classifier
}

func (c *config) GetTransactions() transactions.Transactions {
	return c.Transactions
}
