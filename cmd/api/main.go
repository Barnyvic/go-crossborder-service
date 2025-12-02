package main

import (
	"context"
	"encoding/json"
	"log"

	"github.com/labstack/echo/v4"
	"github.com/victo/go-crossborder-service/config"
	"github.com/victo/go-crossborder-service/internal/delivery/http"
	"github.com/victo/go-crossborder-service/internal/domain"
	"github.com/victo/go-crossborder-service/internal/infrastructure"
	"github.com/victo/go-crossborder-service/internal/repository"
	"github.com/victo/go-crossborder-service/internal/service"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := infrastructure.NewPostgresDB(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	err = db.AutoMigrate(&domain.User{}, &domain.Wallet{}, &domain.Transaction{})
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	rdb := infrastructure.NewRedisClient(cfg.Redis)
	if err := infrastructure.CheckRedisConnection(context.Background(), rdb); err != nil {
		log.Printf("Warning: Redis not connected: %v", err)
	}

	queue := infrastructure.NewRedisQueue(rdb)
	exchangeProvider := infrastructure.NewMockExchangeRateProvider()

	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)
	txRepo := repository.NewTransactionRepository(db)
	exchangeSvc := service.NewExchangeService(exchangeProvider, rdb)
	authSvc, err := service.NewAuthService(userRepo, cfg.Auth.PrivateKeyPath, cfg.Auth.PublicKeyPath)
	if err != nil {
		log.Fatalf("Failed to create auth service: %v", err)
	}
	txSvc := service.NewTransactionService(txRepo, walletRepo, exchangeSvc, queue)

	queue.Subscribe(context.Background(), "transactions", func(payload []byte) error {
		var tx domain.Transaction
		if err := json.Unmarshal(payload, &tx); err != nil {
			return err
		}
		log.Printf("Processing transaction: %d", tx.ID)
		
		if s, ok := txSvc.(interface {
			Process(ctx context.Context, txID int64) error
		}); ok {
			return s.Process(context.Background(), tx.ID)
		}
		return nil
	})

	e := echo.New()
	http.NewHandler(e, authSvc, txSvc, cfg.Auth.PublicKeyPath)

	log.Printf("Starting server on port %s", cfg.Server.Port)
	if err := e.Start(":" + cfg.Server.Port); err != nil {
		log.Fatal(err)
	}
}
