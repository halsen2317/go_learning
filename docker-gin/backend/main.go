package main

import (
	"fmt"
	"log"

	"docker-gin/config"
	"docker-gin/controller"
	"docker-gin/repository"
	"docker-gin/routes"
	"docker-gin/service"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	cfg := config.Load()

	db, err := gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	userRepo := repository.NewUserRepo(db)
	wordRepo := repository.NewWordRepo(db)

	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret)
	aiSvc := service.NewAIService(cfg)
	wordSvc := service.NewWordService(wordRepo, aiSvc)

	authCtr := controller.NewAuthController(authSvc)
	wordCtr := controller.NewWordController(wordSvc)

	r := routes.Setup(cfg, authCtr, wordCtr)

	addr := fmt.Sprintf(":%s", cfg.ServerPort)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
