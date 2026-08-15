package routes

import (
	_ "net/http"

	"github.com/gin-gonic/gin"

	"FakeDetectionGo/core/handlers"
	"FakeDetectionGo/core/middleware"
)

func RegisterSiteTokenRoutes(
	router *gin.RouterGroup,
	siteTokenHandler *handlers.SiteTokenHandler,
) {
	siteTokens := router.Group("/api")

	siteTokens.Use(
		middleware.AuthenticateToken(),
	)

	siteTokens.POST(
		"/save-token-user",
		gin.WrapF(siteTokenHandler.SaveToken),
	)
}
