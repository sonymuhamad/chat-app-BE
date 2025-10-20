package main

import (
	"context"
	"log"

	"chat-app-BE/config"
	_ "chat-app-BE/db/migrations" // side-effect import to register migrations
	dbconn "chat-app-BE/internal/db"

	migrate "github.com/xakep666/mongo-migrate"
)

func main() {
	cfg := config.LoadEnvConfig()

	client, err := dbconn.ConnectMongo(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect mongodb: %v", err)
	}
	defer func() {
		_ = client.Disconnect(context.Background())
	}()

	database := client.Database("chat-app")

	migrate.SetDatabase(database)

	if err := migrate.Up(context.Background(), migrate.AllAvailable); err != nil {
		log.Fatalf("migration up failed: %v", err)
	}

	log.Println("migrations applied successfully")
}
