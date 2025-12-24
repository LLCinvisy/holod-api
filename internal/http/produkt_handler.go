
package http

import (
	"net/http"
	"time"

	"holod/internal/model"
	"holod/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ProduktHandler struct {
	store *store.ProduktStore
}

func NewProduktHandler(store *store.ProduktStore) *ProduktHandler {
	return &ProduktHandler{store: store}
}

func (h *ProduktHandler) Add(c *gin.Context) {
	var p model.Produkt
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	p.ID = uuid.New().String()
	p.AddedAt = time.Now()

	h.store.Add(p)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *ProduktHandler) List(c *gin.Context) {
	list := h.store.List()
	c.JSON(http.StatusOK, list)
}
