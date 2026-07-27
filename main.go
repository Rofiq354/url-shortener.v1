package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// Config (override with env vars)
	port := getEnv("PORT", "8000")
	dbPath := getEnv("DB_PATH", "./urls.db")
	baseURL := getEnv("BASE_URL", "http://localhost:"+port)

	// Database
	db, err := InitDB(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()
	log.Println("✅ Database ready:", dbPath)

	// Router
	r := gin.Default()
	r.LoadHTMLGlob("templates/*")

	h := &Handler{DB: db, BaseURL: baseURL}

	r.GET("/", h.IndexHandler)
	r.POST("/shorten", h.ShortenHanler)
	r.GET("/qr/:code", h.QRHandler)

	// Redirect must be last - catches any /:code that isn't a known route
	r.GET("/:code", h.RedirectHandler)

	log.Printf("🚀 Server running at %s", baseURL)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}