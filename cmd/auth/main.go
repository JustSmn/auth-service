package main

import (
	"auth-service/configs"
	"auth-service/internal/handlers"
	"auth-service/internal/service"
	"auth-service/internal/store"
	"fmt"
	"log"
	"net/http"
)

func main() {
	cfg := configs.LoadConfig()

	// memoryStore := store.NewInMemoryStore()

	var userStore store.UserStore

	if cfg.DatabaseURL != "" && cfg.DatabaseURL != "in-memory" {

		fmt.Println("Trying to connect to PostgreSQL...")

		postgresStore, err := store.NewPostgreSQLStore(cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("Failed to connect to PostgreSQL: %v", err)
		}
		defer postgresStore.Close()
		userStore = postgresStore
		fmt.Println("Connected to PostgreSQL on port ", cfg.DBPort)
	} else {
		userStore = store.NewInMemoryStore()
		fmt.Println("Using InMemoryStore (only for tests)")
	}

	userService := &service.UserServiceImpl{
		Store:     userStore,
		JWTSecret: cfg.JWTSecret,
	}

	authHandler := handlers.NewAuthHandler(userService)
	verifyHandler := handlers.NewVerifyHandler(userService)
	registerHandler := handlers.NewRegisterHandler(userService)

	http.HandleFunc("/login", authHandler.HandleLogin)
	http.HandleFunc("/verify", verifyHandler.HandleVerify)
	http.HandleFunc("/register", registerHandler.HandleRegister)

	port := ":" + cfg.ServerPort
	fmt.Println("Staring server on: ", cfg.ServerPort)
	log.Fatal(http.ListenAndServe(port, nil))
}
