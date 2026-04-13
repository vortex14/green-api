package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"green-api/internal/app/model"
	"green-api/internal/app/port"
)

type GreenAPIHandler struct {
	useCase port.GreenAPIUseCase
}

// NewGreenAPIHandler creates HTTP handler adapter.
func NewGreenAPIHandler(useCase port.GreenAPIUseCase) *GreenAPIHandler {
	return &GreenAPIHandler{useCase: useCase}
}

func (h *GreenAPIHandler) GetSettings(c *gin.Context) {
	var creds model.InstanceCredentials
	if err := c.ShouldBindJSON(&creds); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.useCase.GetSettings(c.Request.Context(), creds)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Data(http.StatusOK, "application/json", resp.Data)
}

func (h *GreenAPIHandler) GetStateInstance(c *gin.Context) {
	var creds model.InstanceCredentials
	if err := c.ShouldBindJSON(&creds); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.useCase.GetStateInstance(c.Request.Context(), creds)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Data(http.StatusOK, "application/json", resp.Data)
}

func (h *GreenAPIHandler) SendMessage(c *gin.Context) {
	var req model.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.useCase.SendMessage(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Data(http.StatusOK, "application/json", resp.Data)
}

func (h *GreenAPIHandler) SendFileByURL(c *gin.Context) {
	var req model.SendFileByURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.useCase.SendFileByURL(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.Data(http.StatusOK, "application/json", resp.Data)
}
