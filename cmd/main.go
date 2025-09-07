package main

import (
	"vueltito-bot/internal/helpers/config"
	"vueltito-bot/internal/helpers/logger"
	"vueltito-bot/pkg/routes"
)

func main() {
	logger.Init("info")
	config := config.NewConfig()
	bot, u := config.LoadConfigBot()

	updates := bot.GetUpdatesChan(u)

	r := routes.NewRouter(config, bot, updates)
	r.RunRoutes()
}
