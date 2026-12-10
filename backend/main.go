package main

import (
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"live-polling-backend/config"
	"live-polling-backend/database"
	"live-polling-backend/handlers"
	"live-polling-backend/middleware"
	"live-polling-backend/services"
)

func main() {
	cfg := config.Load()
	if gin.Mode() == gin.ReleaseMode && cfg.JWTSecret == "dev-secret-change-me" {
		log.Fatal("JWT_SECRET must be set in production")
	}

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

	db := mongoClient.Database("livepolls")
	if err := database.EnsureIndexes(db); err != nil {
		log.Fatalf("index creation failed: %v", err)
	}

	resultsService := services.NewResultsService(rdb, db)

	authHandler := handlers.NewAuthHandler(db, cfg.JWTSecret)
	pollHandler := handlers.NewPollHandler(db, resultsService)
	voteHandler := handlers.NewVoteHandler(db, resultsService)

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{cfg.CORSOrigin},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{cfg.CORSOrigin},
		AllowMethods: []string{"GET", "POST", "OPTIONS"},
		AllowHeaders: []string{"Authorization", "Content-Type", "X-Voter-ID"},
	}))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")

	// Public routes
	api.POST("/auth/signup", authHandler.Signup)
	api.POST("/auth/login", authHandler.Login)
	api.GET("/polls/:id", pollHandler.Get)
	api.GET("/polls/:id/results", voteHandler.Results)
	api.GET("/polls/:id/stream", voteHandler.Stream)
	api.POST("/polls/:id/vote", voteHandler.Vote)

	// Protected routes (valid JWT required)
	protected := api.Group("/")
	protected.Use(middleware.RequireAuth([]byte(cfg.JWTSecret)))
	protected.GET("/me", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"userId": c.GetString("userID")})
	})
	protected.POST("/polls", pollHandler.Create)
	protected.GET("/polls", pollHandler.ListMine)
	protected.POST("/polls/:id/close", pollHandler.Close)

	r.Run(":" + cfg.Port)
}