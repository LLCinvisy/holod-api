package main

import (
	"github.com/gin-gonic/gin"
	"holod/internal/http"
)

func main() {
	r := gin.Default()
	http.SetupRoutes(r)
	r.Run(":8080")
}
