package routes

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"vueltito-bot/internal/helpers/config"
	"vueltito-bot/internal/helpers/logger"
	"vueltito-bot/pkg"
	"vueltito-bot/pkg/models"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	log "github.com/sirupsen/logrus"
)

type (
	Router interface {
		RunRoutes()
		helpToUser(chatID int64)
		initMonth(text string, chatID int64)
		finishMonth(chatID int64)
		resumeMonth(chatID int64)
	}

	router struct {
		config  config.Config
		bot     *tgbotapi.BotAPI
		updates tgbotapi.UpdatesChannel
	}
)

func NewRouter(config config.Config, bot *tgbotapi.BotAPI, updates tgbotapi.UpdatesChannel) Router {
	return &router{
		config:  config,
		bot:     bot,
		updates: updates,
	}
}

func (r *router) RunRoutes() {
	for update := range r.updates {
		if update.Message == nil { // ignore messages that noty contain text
			continue
		}
		// Chat tracking
		r.config.GetChat().TrackChat(update.Message)

		chatID := update.Message.Chat.ID
		text := strings.TrimSpace(update.Message.Text)

		// /start y /help
		if text == "/start" || text == "/help" {
			r.helpToUser(chatID)
			continue
		}

		// /iniciar_mes [fecha]
		if strings.HasPrefix(text, "/iniciar_mes") {
			r.initMonth(text, chatID)
			continue
		}

		// /agregar_gasto <monto> <detalle>
		if after, ok := strings.CutPrefix(text, "/agregar_gasto"); ok {
			r.addExpense(chatID, update, after)
			continue
		}

		// /resumen
		if text == "/resumen" {
			r.resumeMonth(chatID)
			continue
		}

		// /cerrar_mes
		if text == "/cerrar_mes" {
			r.finishMonth(chatID)
			continue
		}
	}
}

func (r *router) addExpense(chatID int64, update tgbotapi.Update, args string) {
	amount, note, perr := r.config.GetHelper().ParseAddExpenseArgs(strings.TrimSpace(args))
	if perr != nil {
		logger.Log.WithFields(log.Fields{
			"chatID": chatID,
			"args":   args,
			"action": "ParseAddExpenseArgs",
		}).Error(perr)
		r.bot.Send(tgbotapi.NewMessage(chatID, "Uso: /agregar_gasto <monto> <detalle>"))
		return
	}

	cycle, err := r.config.GetCycles().GetActiveCycle(chatID)
	if err != nil {
		logger.Log.WithFields(log.Fields{
			"chatID": chatID,
			"args":   args,
			"action": "GetActiveCycle",
		}).Error(err)
		r.bot.Send(tgbotapi.NewMessage(chatID, "❌ No hay ciclo activo. Usá /iniciar_mes"))
		return
	}

	category := r.config.GetClassifier().CategorizeExpense(note)
	tx := models.Transaction{
		CycleID:   cycle.ID,
		UserID:    update.Message.From.ID,
		UserName:  update.Message.From.UserName,
		Amount:    amount,
		Category:  category,
		Note:      note,
		ChatID:    chatID,
		Timestamp: time.Now(),
	}
	if err := r.config.GetTransactions().SaveTransaction(tx); err == nil {
		r.bot.Send(tgbotapi.NewMessage(chatID, fmt.Sprintf("✅ Gasto: %.2f — %s\nCategoría: %s", amount, note, category)))
		return
	}

	logger.Log.WithFields(log.Fields{
		"chatID":      chatID,
		"args":        args,
		"transaction": tx,
		"action":      "SaveTransaction",
	}).Error("error to save expense")

	r.bot.Send(tgbotapi.NewMessage(chatID, "❌ Error al guardar gasto"))
}

func (r *router) resumeMonth(chatID int64) {
	cycle, err := r.config.GetCycles().GetActiveCycle(chatID)
	if err != nil {
		logger.Log.WithFields(log.Fields{
			"chatID": chatID,
			"action": "GetActiveCycle",
		}).Error(err)
		r.bot.Send(tgbotapi.NewMessage(chatID, "❌ No hay ciclo activo. Usá /iniciar_mes"))
		return
	}
	summary, total, err := r.config.GetTransactions().GetSummary(chatID, cycle.ID)
	if err != nil {
		logger.Log.WithFields(log.Fields{
			"chatID":  chatID,
			"cycleID": cycle.ID,
			"action":  "GetSummary",
		}).Error(err)
		r.bot.Send(tgbotapi.NewMessage(chatID, "❌ Error al obtener resumen"))
		return
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📊 Resumen (%s–hoy)\nTotal gastado: %.2f\n", cycle.StartDate.Format("2006-01-02"), total))
	for _, cat := range pkg.Categories {
		if v, ok := summary[cat]; ok {
			sb.WriteString(fmt.Sprintf("• %s: %.2f\n", cat, v))
		}
	}
	// Mostrar otras categorías no listadas
	for cat, v := range summary {
		known := slices.Contains(pkg.Categories, cat)
		if !known {
			sb.WriteString(fmt.Sprintf("• %s: %.2f\n", cat, v))
		}
	}
	r.bot.Send(tgbotapi.NewMessage(chatID, sb.String()))
}

func (r *router) finishMonth(chatID int64) {
	cycle, err := r.config.GetCycles().CloseCycle(chatID, time.Now())
	if err != nil {
		logger.Log.WithFields(log.Fields{
			"chatID": chatID,
			"action": "CloseCycle",
		}).Error(err)
		r.bot.Send(tgbotapi.NewMessage(chatID, "❌ No hay ciclo activo para cerrar"))
		return
	}
	summary, total, err := r.config.GetTransactions().GetSummary(chatID, cycle.ID)
	if err != nil {
		logger.Log.WithFields(log.Fields{
			"chatID":  chatID,
			"cycleID": cycle.ID,
			"action":  "GetSummary",
		}).Error(err)
		r.bot.Send(tgbotapi.NewMessage(chatID, "❌ Error al obtener resumen final"))
		return
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("✅ Ciclo cerrado (%s – %s)\n", cycle.StartDate.Format("2006-01-02"), time.Now().Format("(2006-01-02)")))
	sb.WriteString(fmt.Sprintf("Total gastado: %.2f\n", total))
	for cat, val := range summary {
		sb.WriteString(fmt.Sprintf("• %s: %.2f\n", cat, val))
	}
	r.bot.Send(tgbotapi.NewMessage(chatID, sb.String()))
}

func (r *router) helpToUser(chatID int64) {
	msg := "👋 Hola! Soy el bot de vueltito.\n\n" +
		"Comandos:\n" +
		"/iniciar_mes [YYYY-MM-DD] — inicia ciclo de gastos (si no pasás fecha, usa hoy).\n" +
		"/agregar_gasto <monto> <detalle> — registra un gasto y lo categorizo.\n" +
		"/resumen — totales por categoría del ciclo activo.\n" +
		"/cerrar_mes — cierra el ciclo activo y muestra resumen final.\n"
	r.bot.Send(tgbotapi.NewMessage(chatID, msg))
}

func (r *router) initMonth(text string, chatID int64) {
	args := strings.TrimSpace(strings.TrimPrefix(text, "/iniciar_mes"))
	start := time.Now()
	if args != "" {
		if parsed, err := time.Parse("2006-01-02", args); err == nil {
			start = parsed
		}
	}
	if _, err := r.config.GetCycles().StartCycle(chatID, start); err != nil {
		logger.Log.WithFields(log.Fields{
			"chatID": chatID,
			"action": "StartCycle",
		}).Error(err)
		r.bot.Send(tgbotapi.NewMessage(chatID, "❌ Error al iniciar ciclo"))
	} else {
		r.bot.Send(tgbotapi.NewMessage(chatID, fmt.Sprintf("📅 Ciclo iniciado el %s", start.Format("2006-01-02"))))
	}
}
