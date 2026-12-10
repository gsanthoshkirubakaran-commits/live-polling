package config

import "os"

type Config struct {
	Port       string
	MongoURI   string
	RedisURL   string
	JWTSecret  string
	CORSOrigin string
}

func Load() Config {
	return Config{
		Port:       get("PORT", "8080"),
		MongoURI:   get("MONGO_URI", "mongodb+srv://pollapp2:PollApp6508Secure@cluster0.yth7bcs.mongodb.net/"),
		RedisURL:   get("REDIS_URL", "rediss://default:gQAAAAAAA9epAAIgcDJmYWEzNGVkZjcxMGE0MGU0YjI1YjRiYTYxZDI2NTMyMA@aware-stag-251817.upstash.io:6379"),
		JWTSecret:  get("JWT_SECRET", "7fd221572f8198464160f980668cfdc10c5d10387ff78f778c6dff4a9c5f2fb9"),
		CORSOrigin: get("CORS_ORIGIN", "https://live-polling-umber.vercel.app/login"),
	}
}

func get(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}