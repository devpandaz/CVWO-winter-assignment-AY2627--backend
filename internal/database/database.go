package database

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Database struct {
	*gorm.DB
}

func SetDBMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		db := GetDB()
		timeoutContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		ctx := context.WithValue(r.Context(), "DB", &Database{db.WithContext(timeoutContext)})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetDB() *Database {
	if err := godotenv.Load(".env"); err != nil {
		log.Fatal(err)
	}

	dsn := os.Getenv("DSN")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		// failed to connect to database
		log.Fatal(err)
	}

	return &Database{db}
}
