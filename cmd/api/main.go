package main

import (
	"log"

	"holod/internal/http"
	"holod/internal/store"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	dbPath := "./holod.db"

	produktStore, err := store.NewProduktStore(dbPath)
	if err != nil {
		log.Fatal(err)
	}

	produktHandler := http.NewProduktHandler(produktStore)

	http.SetupRoutes(r, produktHandler)

	log.Println("API started on :8080")
	r.Run(":8080")
}
