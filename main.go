package main

import (
	"log"

	"github.com/ShiranaiZo/template-golang/app/database/model"
	"github.com/ShiranaiZo/template-golang/app/handler"
	"github.com/ShiranaiZo/template-golang/app/repository"
	"github.com/ShiranaiZo/template-golang/app/service"
	"github.com/ShiranaiZo/template-golang/config"
	"github.com/ShiranaiZo/template-golang/middleware"
	"github.com/ShiranaiZo/template-golang/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Load config
	cfg := config.LoadConfig()

	// 2. Initialize Database
	db, err := config.ConnectPostgres(cfg)
	if err != nil {
		log.Fatalf("Database initialization error: %v", err)
	}

	// 3. Auto Migration
	if err := db.AutoMigrate(&model.Contact{}); err != nil {
		log.Fatalf("Auto migration error: %v", err)
	}

	// 4. Initialize layers
	// Health
	healthRepo := repository.NewHealthRepository(db)
	healthService := service.NewHealthService(healthRepo)
	healthHandler := handler.NewHealthHandler(healthService)

	// Contact
	contactRepo := repository.NewContactRepository(db)
	contactService := service.NewContactService(contactRepo)
	contactHandler := handler.NewContactHandler(contactService)

	// 5. Setup Gin
	r := gin.New()

	// 6. Use basic middlewares
	r.Use(middleware.Logger())
	r.Use(middleware.Recovery())

	// 7. Define Routes
	routes.RegisterApiRoutes(r, healthHandler, contactHandler)

	// 8. Start Server
	log.Printf("Server starting on port %s", cfg.AppPort)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("Server launch error: %v", err)
	}
}
