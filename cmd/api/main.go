package main

import (
	"log"
	"twelvefactor-go/internals/config"
	"twelvefactor-go/internals/database"
	"twelvefactor-go/internals/handler"
	"twelvefactor-go/internals/repository"
	"twelvefactor-go/internals/server"
)

func main() {
	cfg := config.LoadConfig()

	db := database.Connect(cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBPort, cfg.DBName)

	repo := repository.NewProductRepository(db)

	handler := handler.NewProductHandler(repo)

	log.Println("Server starting on port 8080")

	server.Start(handler)

}
