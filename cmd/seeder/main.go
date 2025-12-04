package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"

	"github.com/victo/go-crossborder-service/config"
	"github.com/victo/go-crossborder-service/internal/domain"
	"github.com/victo/go-crossborder-service/internal/infrastructure"
	"github.com/victo/go-crossborder-service/internal/repository"
	"golang.org/x/crypto/bcrypt"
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

	userRepo := repository.NewUserRepository(db)
	walletRepo := repository.NewWalletRepository(db)

	ctx := context.Background()

	for i := 1; i <= 10; i++ {
		email := fmt.Sprintf("user%d@example.com", i)
		existing, _ := userRepo.GetByEmail(ctx, email)
		if existing != nil {
			log.Printf("User %s already exists", email)
			continue
		}

		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
		user := &domain.User{
			Name:     fmt.Sprintf("User %d", i),
			Email:    email,
			Password: string(hashedPassword),
		}

		if err := userRepo.Create(ctx, user); err != nil {
			log.Printf("Failed to create user %s: %v", email, err)
			continue
		}
		log.Printf("Created user %s", email)

		currencies := []string{"USD", "EUR"}
		for _, currency := range currencies {
			wallet := &domain.Wallet{
				UserID:   user.ID,
				Currency: currency,
				Balance:  1000.0 + rand.Float64()*1000.0,
			}
			if err := walletRepo.Create(ctx, wallet); err != nil {
				log.Printf("Failed to create %s wallet for user %s: %v", currency, email, err)
			} else {
				log.Printf("Created %s wallet for user %s with balance %.2f", currency, email, wallet.Balance)
			}
		}
	}

	log.Println("Seeding completed.")
}
