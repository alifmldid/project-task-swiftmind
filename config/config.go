package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB
var Redis *redis.Client

func mustGet(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func InitDB() {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		mustGet("DB_HOST", "localhost"),
		mustGet("DB_USER", "postgres"),
		mustGet("DB_PASS", "postgres"),
		mustGet("DB_NAME", "appdb"),
		mustGet("DB_PORT", "5432"),
	)
	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("DB connect error: %v", err)
	}
	sqlDB, _ := DB.DB()
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
}

func InitRedis() {
	addr := mustGet("REDIS_HOST", "localhost") + ":" + mustGet("REDIS_PORT", "6379")
	Redis = redis.NewClient(&redis.Options{Addr: addr})
	if _, err := Redis.Ping(Redis.Context()).Result(); err != nil {
		log.Fatalf("Redis connect error: %v", err)
	}
}
