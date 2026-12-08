package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"live-polling-backend/config"
	"live-polling-backend/database"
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

	_ = mongoClient // used in the next step
	_ = rdb

	r := gin.Default()
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.Run(":" + cfg.Port)
}