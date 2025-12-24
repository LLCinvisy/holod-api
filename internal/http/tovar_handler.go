package http

import (
	"net/http"

	"holod/internal/store"

	"github.com/gin-gonic/gin"
)

type TovarHandler struct {
	store *store.TovarStore
}

func NewTovarHandler(s *store.TovarStore) *TovarHandler {
	return &TovarHandler{store: s}
}

func (h *TovarHandler) GetByShtrih(c *gin.Context) {
	shtrih := c.Param("shtrih")

	t, ok := h.store.GetByShtrih(shtrih)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "tovar ne naiden"})
		return
	}

	c.JSON(http.StatusOK, t)
}
