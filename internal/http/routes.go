
package http

import "github.com/gin-gonic/gin"

func SetupRoutes(r *gin.Engine, produktHandler *ProduktHandler) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true})
	})

	r.GET("/produkty", produktHandler.List)
	r.POST("/produkty", produktHandler.Add)
}
