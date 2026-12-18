package server

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/Julia-Marcal/event-driven-transactions/internal/infrastructure/config"
	"github.com/Julia-Marcal/event-driven-transactions/internal/infrastructure/mongodb"
	rabbit "github.com/Julia-Marcal/event-driven-transactions/internal/infrastructure/rabbitmq"
	"github.com/Julia-Marcal/event-driven-transactions/internal/router"
)

func Start(ctx context.Context) error {
	logger := buildLogger()
	cfg := config.Load()

	if err := pingMongo(ctx); err != nil {
		return err
	}

	consumerCfg := rabbit.DefaultConsumerConfig(cfg.RabbitMQURL)
	consumerCfg.Logger = logger
	consumer, err := rabbit.StartConsumer(consumerCfg)
	if err != nil {
		return err
	}
	defer func() { _ = consumer.Close() }()

	srv := router.Router(cfg.Port)
	serverErr := make(chan error, 1)
	go func() {
		logger.Printf("balance-service listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
			return
		}
		serverErr <- nil
	}()

	select {
	case <-ctx.Done():
		logger.Println("shutdown requested")
	case err := <-serverErr:
		if err != nil {
			return err
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("http shutdown failed", "error", err)
	}
	return nil
}

func buildLogger() *log.Logger {
	return log.New(os.Stdout, "balance-service: ", log.LstdFlags|log.Lmsgprefix)
}

func pingMongo(parentCtx context.Context) error {
	connCtx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
	defer cancel()
	client, err := mongodb.Connect(connCtx)
	if err != nil {
		return err
	}
	return mongodb.Disconnect(context.Background(), client)
}
