package routes

import (
	"fmt"

	"github.com/ShiranaiZo/template-golang/app/handler"
	"github.com/gin-gonic/gin"
)

func RegisterApiRoutes(r *gin.Engine, healthHandler *handler.HealthHandler, contactHandler *handler.ContactHandler) {
	// Root route
	r.GET("/", healthHandler.Check)

	api := r.Group(fmt.Sprintf("/%s/%s", "api", "v1"))
	{
		api.GET("/health", healthHandler.Check)

		// Contact Module
		api.POST("/contacts", contactHandler.Create)
		api.GET("/contacts", contactHandler.GetAll)
		api.GET("/contacts/:id", contactHandler.GetByID)
		api.PUT("/contacts/:id", contactHandler.Update)
		api.DELETE("/contacts/:id", contactHandler.Delete)
	}
}
