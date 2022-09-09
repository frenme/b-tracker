package main

import (
	"habit-tracker/internal/handler"
	"habit-tracker/internal/service"
	"habit-tracker/internal/storage"
	"log"
	"net/http"
	"os"
)

func main() {
	dbPath := getEnv("DB_PATH", "habits.db")
	port := getEnv("PORT", "8080")

	sqliteStorage, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}
	defer sqliteStorage.Close()

	habitService := service.NewHabitService(sqliteStorage, sqliteStorage, sqliteStorage)
	habitHandler := handler.NewHabitHandler(habitService)

	router := handler.NewRouter(habitHandler)

	log.Printf("Starting server on port %s", port)
	log.Printf("Database: %s", dbPath)

	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}