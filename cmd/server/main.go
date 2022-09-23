package main

import (
	"habit-tracker/internal/config"
	"habit-tracker/internal/handler"
	"habit-tracker/internal/service"
	"habit-tracker/internal/storage"
	"log"
	"net/http"
)

func main() {
	cfg := config.Load()

	sqliteStorage, err := storage.NewSQLiteStorage(cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}
	defer sqliteStorage.Close()

	habitService := service.NewHabitService(sqliteStorage, sqliteStorage, sqliteStorage)
	habitHandler := handler.NewHabitHandler(habitService)

	router := handler.NewRouter(habitHandler)

	log.Printf("Starting server on port %s", cfg.Port)
	log.Printf("Database: %s", cfg.DBPath)

	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}