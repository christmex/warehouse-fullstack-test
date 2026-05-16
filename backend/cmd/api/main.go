package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/logique/warehouse/internal/config"
	"github.com/logique/warehouse/internal/handler"
	"github.com/logique/warehouse/internal/logger"
	"github.com/logique/warehouse/internal/repository"
	"github.com/logique/warehouse/internal/router"
	"github.com/logique/warehouse/internal/service"
	"github.com/logique/warehouse/internal/validator"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	log := logger.New(cfg.LogLevel)
	slog.SetDefault(log)

	pool, err := repository.NewPool(context.Background(), cfg.DatabaseDSN())
	if err != nil {
		log.Error("failed to connect to database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := repository.Migrate(context.Background(), pool, "./migrations"); err != nil {
		log.Error("failed to run migrations", "err", err)
		os.Exit(1)
	}

	v := validator.New()

	itemRepo := repository.NewItemRepository(pool)
	stockRepo := repository.NewStockRepository(pool)
	locationRepo := repository.NewLocationRepository(pool)

	itemSvc := service.NewItemService(itemRepo, log)
	stockSvc := service.NewStockService(stockRepo, itemRepo, locationRepo, log)

	itemH := handler.NewItemHandler(itemSvc, v)
	stockH := handler.NewStockHandler(stockSvc, v)
	locationH := handler.NewLocationHandler(locationRepo)

	r := router.New(log, itemH, stockH, locationH)

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Info("server starting", "port", cfg.AppPort, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Info("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error("graceful shutdown failed", "err", err)
	}
}
