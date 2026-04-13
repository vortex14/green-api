package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"green-api/infrastructure/http/handler"
)

func New(greenHandler *handler.GreenAPIHandler) *gin.Engine {
	r := gin.Default()
	r.Static("/web", "./web")

	r.GET("/", func(c *gin.Context) {
		c.File("web/index.html")
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	{
		api.POST("/getSettings", greenHandler.GetSettings)
		api.POST("/getStateInstance", greenHandler.GetStateInstance)
		api.POST("/sendMessage", greenHandler.SendMessage)
		api.POST("/sendFileByUrl", greenHandler.SendFileByURL)
	}

	return r
}
