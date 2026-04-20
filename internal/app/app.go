package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"pacu/internal/bot"
	"pacu/internal/config"
	"pacu/internal/metrics"
	"pacu/internal/storage"
)

func Run(ctx context.Context, cfg config.Config) error {
	store, err := storage.NewPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create postgres storage: %w", err)
	}
	defer store.Close()

	if err := store.EnsureSchema(ctx); err != nil {
		return fmt.Errorf("ensure schema: %w", err)
	}

	metricsServer := metrics.NewServer(cfg.MetricsAddr, store)
	if err := metricsServer.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("start metrics server: %w", err)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), metrics.ShutdownTimeout)
		defer cancel()
		_ = metricsServer.Shutdown(shutdownCtx)
	}()

	telegramBot, err := tgbotapi.NewBotAPI(cfg.TelegramToken)
	if err != nil {
		return fmt.Errorf("create telegram client: %w", err)
	}
	telegramBot.Debug = cfg.BotDebug

	handler := bot.NewHandler(telegramBot, store)
	if err := handler.Run(ctx); err != nil {
		return fmt.Errorf("run bot: %w", err)
	}

	return nil
}
