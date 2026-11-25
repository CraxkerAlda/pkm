package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	DNS           string
	RedisHost     string
	RedisPort     int
	RedisPassword string
	RedisDB       int
	AIHost        string // 👈 URL del servidor Llama.cpp / IA
}

var Env Config

func LoadConfig() {
	if err := godotenv.Load(); err != nil {
		log.Println("Aviso: No se encontró archivo .env local, leyendo variables del entorno del sistema...")
	}

	rPort, _ := strconv.Atoi(getEnv("REDIS_PORT", "6379"))
	rDB, _ := strconv.Atoi(getEnv("REDIS_DB", "0"))

	Env = Config{
		Port:          getEnv("APP_PORT", ":8080"),
		DNS:           getEnv("DB_DSN", ""),
		RedisHost:     getEnv("REDIS_HOST", ""),
		RedisPort:     rPort,
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       rDB,
		AIHost:        getEnv("AI_HOST", "http://localhost:9090"), // Fallback a local
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return fallback
}
