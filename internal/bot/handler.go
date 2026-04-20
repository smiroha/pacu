package bot

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"pacu/internal/storage"
)

type Handler struct {
	bot   *tgbotapi.BotAPI
	store *storage.Postgres
}

func NewHandler(bot *tgbotapi.BotAPI, store *storage.Postgres) *Handler {
	return &Handler{
		bot:   bot,
		store: store,
	}
}

func (h *Handler) Run(ctx context.Context) error {
	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 30

	updates := h.bot.GetUpdatesChan(updateConfig)
	defer h.bot.StopReceivingUpdates()

	for {
		select {
		case <-ctx.Done():
			return nil
		case update, ok := <-updates:
			if !ok {
				return nil
			}

			if update.Message == nil {
				continue
			}

			if err := h.handleMessage(ctx, update.Message); err != nil {
				log.Printf("handle update: %v", err)
				h.sendText(update.Message.Chat.ID, "Something went wrong. Please try again.")
			}
		}
	}
}

func (h *Handler) handleMessage(ctx context.Context, message *tgbotapi.Message) error {
	if message.From == nil {
		h.sendText(message.Chat.ID, "This message has no user context, so it cannot be processed.")
		return nil
	}

	if !message.IsCommand() {
		h.sendText(message.Chat.ID, helpText())
		return nil
	}

	switch message.Command() {
	case "start", "help":
		h.sendText(message.Chat.ID, helpText())
		return nil
	case "add":
		return h.handleAdd(ctx, message)
	case "summary":
		return h.handleSummary(ctx, message)
	default:
		h.sendText(message.Chat.ID, "Unknown command.\n\n"+helpText())
		return nil
	}
}

func (h *Handler) handleAdd(ctx context.Context, message *tgbotapi.Message) error {
	fields := strings.Fields(message.CommandArguments())
	if len(fields) < 2 {
		h.sendText(message.Chat.ID, "Usage: /add <amount> <title>\nExample: /add 12.50 sushi")
		return nil
	}

	amount, err := strconv.ParseFloat(strings.ReplaceAll(fields[0], ",", "."), 64)
	if err != nil || amount <= 0 {
		h.sendText(message.Chat.ID, "Amount must be a positive number.\nExample: /add 12.50 sushi")
		return nil
	}

	title := strings.TrimSpace(strings.Join(fields[1:], " "))
	if title == "" {
		h.sendText(message.Chat.ID, "Please provide a title for the food entry.")
		return nil
	}

	entry := storage.FoodEntry{
		UserID:     message.From.ID,
		ChatID:     message.Chat.ID,
		Amount:     amount,
		Title:      title,
		OccurredAt: time.Now().UTC(),
	}

	if err := h.store.CreateEntry(ctx, entry); err != nil {
		return fmt.Errorf("create entry: %w", err)
	}

	h.sendText(message.Chat.ID, fmt.Sprintf("Saved %.2f for %s", amount, title))
	return nil
}

func (h *Handler) handleSummary(ctx context.Context, message *tgbotapi.Message) error {
	period := strings.ToLower(strings.TrimSpace(message.CommandArguments()))
	if period == "" {
		period = "month"
	}

	grouping, label, err := parseGrouping(period)
	if err != nil {
		h.sendText(message.Chat.ID, err.Error())
		return nil
	}

	summary, err := h.store.SummaryByPeriod(ctx, message.From.ID, grouping)
	if err != nil {
		return fmt.Errorf("load summary: %w", err)
	}

	if len(summary) == 0 {
		h.sendText(message.Chat.ID, fmt.Sprintf("No food entries found for %s.", label))
		return nil
	}

	lines := []string{fmt.Sprintf("%s summary:", summaryTitle(label))}
	for _, item := range summary {
		lines = append(lines, fmt.Sprintf("%s: %.2f", item.Period, item.Total))
	}

	h.sendText(message.Chat.ID, strings.Join(lines, "\n"))
	return nil
}

func (h *Handler) sendText(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := h.bot.Send(msg); err != nil {
		log.Printf("send message: %v", err)
	}
}

func helpText() string {
	return strings.Join([]string{
		"Pacu saves food spending and groups it by period.",
		"",
		"Commands:",
		"/add <amount> <title> - save a food expense",
		"/summary [day|week|month|year] - show grouped totals",
		"/help - show this help",
	}, "\n")
}

func parseGrouping(value string) (storage.Grouping, string, error) {
	switch value {
	case "day":
		return storage.GroupingDay, "day", nil
	case "week":
		return storage.GroupingWeek, "week", nil
	case "month":
		return storage.GroupingMonth, "month", nil
	case "year":
		return storage.GroupingYear, "year", nil
	default:
		return "", "", fmt.Errorf("unknown summary period. Use one of: day, week, month, year")
	}
}

func summaryTitle(label string) string {
	switch label {
	case "day":
		return "Day"
	case "week":
		return "Week"
	case "month":
		return "Month"
	case "year":
		return "Year"
	default:
		return "Summary"
	}
}
