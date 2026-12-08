package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"live-polling-backend/config"
	"live-polling-backend/database"
	"live-polling-backend/handlers"
	"live-polling-backend/middleware"
)

func main() {
	cfg := config.Load()

	mongoClient, err := database.ConnectMongo(cfg.MongoURI)
	if err != nil {
		log.Fatalf("mongo connection failed: %v", err)
	}
	log.Println("connected to MongoDB")

	rdb, err := database.ConnectRedis(cfg.RedisURL)
	if err != nil {
		log.Fatalf("redis connection failed: %v", err)
	}
	log.Println("connected to Redis")
	_ = rdb // used when we build voting

	db := mongoClient.Database("livepolls")
	if err := database.EnsureIndexes(db); err != nil {
		log.Fatalf("index creation failed: %v", err)
	}

	authHandler := handlers.NewAuthHandler(db, cfg.JWTSecret)

	r := gin.Default()
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	api.POST("/auth/signup", authHandler.Signup)
	api.POST("/auth/login", authHandler.Login)

	protected := api.Group("/")
	protected.Use(middleware.RequireAuth([]byte(cfg.JWTSecret)))
	protected.GET("/me", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"userId": c.GetString("userID")})
	})

	r.Run(":" + cfg.Port)
}