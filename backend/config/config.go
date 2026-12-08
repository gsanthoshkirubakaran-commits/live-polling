package config

import "os"

type Config struct {
	Port     string
	MongoURI string
	RedisURL string
	JWTSecret string
}

func Load() Config {
	return Config{
		Port:     get("PORT", "8080"),
		MongoURI: get("MONGO_URI", "mongodb://localhost:27017"),
		RedisURL: get("REDIS_URL", "redis://localhost:6379"),
		JWTSecret: get("JWT_SECRET", "dev-secret-change-me"),
	}
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}