package httpserver

import (
	"github.com/gin-gonic/gin"
)

func NewRouter(h *Handlers) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	api := r.Group("/api")
	{
		api.POST("/email/send", h.SendEmailSync)
		api.POST("/email/enqueue", h.EnqueueEmail)
		api.GET("/health", h.Health)
	}

	return r
}
