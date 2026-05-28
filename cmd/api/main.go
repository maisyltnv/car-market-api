package main

import (
	"log"
	"os"

	"github.com/carmarket/api/internal/config"
	"github.com/carmarket/api/internal/delivery/http/handler"
	"github.com/carmarket/api/internal/delivery/http/router"
	"github.com/carmarket/api/internal/repository"
	"github.com/carmarket/api/internal/usecase"
	"github.com/carmarket/api/pkg/jwt"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	gin.SetMode(cfg.GinMode)
	db, err := repository.NewDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	jwtMgr := jwt.NewManager(cfg.JWTSecret, cfg.JWTExpiry)

	userRepo := repository.NewUserRepository(db)
	carRepo := repository.NewCarRepository(db)
	inspectionRepo := repository.NewInspectionRepository(db)

	authUC := usecase.NewAuthUseCase(userRepo, jwtMgr)
	carUC := usecase.NewCarUseCase(carRepo, cfg.UploadDir, cfg.MaxUploadMB)
	inspectionUC := usecase.NewInspectionUseCase(inspectionRepo, carRepo)

	authH := handler.NewAuthHandler(authUC)
	carH := handler.NewCarHandler(carUC)
	inspectionH := handler.NewInspectionHandler(inspectionUC)
	adminH := handler.NewAdminHandler(db, carRepo)

	r := gin.Default()
	// Allow web/admin apps (different origin) to call the API in dev.
	r.Use(func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		}
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})
	router.Setup(r, jwtMgr, authH, carH, inspectionH, adminH, cfg.UploadDir)

	addr := ":" + cfg.Port
	log.Printf("Car Market API listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
		os.Exit(1)
	}
}
