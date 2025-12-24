package http

import (
	"net/http"

	"holod/internal/service"

	"github.com/gin-gonic/gin"
)

type StorageHandler struct {
	svc *service.StorageService
}

func NewStorageHandler(svc *service.StorageService) *StorageHandler {
	return &StorageHandler{svc: svc}
}

func (h *StorageHandler) List(c *gin.Context) {
	c.JSON(http.StatusOK, h.svc.List())
}
