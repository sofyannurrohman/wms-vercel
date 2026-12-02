package main

import (
	"log"
	"os"

	"trading-barang-vercel/backend/router"
)

func main() {
	r := router.New()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting Trading Barang ERP backend on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
