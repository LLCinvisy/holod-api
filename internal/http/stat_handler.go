package http

import (
	"net/http"

	"holod/internal/store"

	"github.com/gin-gonic/gin"
)

type StatHandler struct {
	store *store.ProduktStore
}

func NewStatHandler(s *store.ProduktStore) *StatHandler {
	return &StatHandler{store: s}
}

func (h *StatHandler) Summary(c *gin.Context) {
	list := h.store.List()

	stat := map[string]int{
		"vsego":        len(list),
		"aktiv":        0,
		"skoro_srok":   0,
		"prosrochen":   0,
		"ispolzovan":   0,
		"utilizirovan": 0,
	}

	for _, p := range list {
		stat[p.Status]++
	}

	c.JSON(http.StatusOK, stat)
}
