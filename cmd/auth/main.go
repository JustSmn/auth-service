package main

import (
	"database/sql"
	"fmt"
	"github.com/JustSmn/auth-service/configs"
	"github.com/JustSmn/auth-service/internal/handlers"
	"github.com/JustSmn/auth-service/internal/service"
	"github.com/JustSmn/auth-service/internal/store"
	"log"
	"net/http"
)

func main() {
	cfg := configs.LoadConfig()

	// memoryStore := store.NewInMemoryStore()

	fmt.Println("Trying to connect to PostgreSQL...")

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to  connect to PostgreSQL: %v", err)
	}

	postgresStore := store.NewPostgreSQLStore(db)
	defer postgresStore.Close()

	fmt.Println("Connected to PostgreSQL on port ", cfg.DBPort)

	userService := &service.UserServiceImpl{
		Store:     postgresStore,
		JWTSecret: cfg.JWTSecret,
	}

	authHandler := handlers.NewAuthHandler(userService)
	verifyHandler := handlers.NewVerifyHandler(userService)
	registerHandler := handlers.NewRegisterHandler(userService)

	http.HandleFunc("/login", authHandler.HandleLogin)
	http.HandleFunc("/verify", verifyHandler.HandleVerify)
	http.HandleFunc("/register", registerHandler.HandleRegister)

	fmt.Println("Staring server on: ", cfg.ServerPort)
	log.Fatal(http.ListenAndServe(":"+cfg.ServerPort, nil))
}
