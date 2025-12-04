package main

import (
	"context"
	"encoding/json"
	"log"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/victo/go-crossborder-service/config"
	"github.com/victo/go-crossborder-service/internal/delivery/http"
	"github.com/victo/go-crossborder-service/internal/domain"
	"github.com/victo/go-crossborder-service/internal/infrastructure"
	"github.com/victo/go-crossborder-service/internal/repository"
	"github.com/victo/go-crossborder-service/internal/service"
)

func main() {
	logger := infrastructure.InitLogger()
	logger.Info("Starting application...")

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

	queue, err := infrastructure.NewRabbitMQAdapter(cfg.RabbitMQ.URL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}

	exchangeProvider := infrastructure.NewMockExchangeRateProvider()

	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)
	txRepo := repository.NewTransactionRepository(db)
	
	tm := infrastructure.NewGormTransactionManager(db)

	exchangeSvc := service.NewExchangeService(exchangeProvider, rdb)
	authSvc, err := service.NewAuthService(userRepo, cfg.Auth.PrivateKeyPath, cfg.Auth.PublicKeyPath)
	if err != nil {
		log.Fatalf("Failed to create auth service: %v", err)
	}
	txSvc := service.NewTransactionService(txRepo, walletRepo, exchangeSvc, queue, tm)

	for i := 0; i < 5; i++ {
		go func(workerID int) {
			log.Printf("Starting worker %d", workerID)
			queue.Subscribe(context.Background(), "transactions", func(payload []byte) error {
				var tx domain.Transaction
				if err := json.Unmarshal(payload, &tx); err != nil {
					log.Printf("Worker %d: Invalid payload: %v", workerID, err)
					return nil 
				}

				log.Printf("Worker %d: Processing tx %d", workerID, tx.ID)
				
				if s, ok := txSvc.(interface {
					Process(ctx context.Context, txID int64) error
				}); ok {
					if err := s.Process(context.Background(), tx.ID); err != nil {
						log.Printf("Worker %d: Failed to process tx %d: %v", workerID, tx.ID, err)
						return err 
					}
				}
				
				log.Printf("Worker %d: Successfully processed tx %d", workerID, tx.ID)
				return nil
			})
		}(i)
	}

	e := echo.New()
	e.Use(http.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())
	
	http.NewHandler(e, authSvc, txSvc, cfg.Auth.PublicKeyPath)

	log.Printf("Starting server on port %s", cfg.Server.Port)
	if err := e.Start(":" + cfg.Server.Port); err != nil {
		log.Fatal(err)
	}
}
