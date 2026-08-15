package routes

import (
	"github.com/gin-gonic/gin"

	"FakeDetectionGo/core/handlers"
)

func RegisterCheckRoutes(
	router *gin.RouterGroup,
	checkHandler *handlers.CheckHandler,
) {
	checks := router.Group("/checks")

	checks.POST(
		"/pass-input",
		gin.WrapF(checkHandler.PassCheck),
	)

	checks.GET(
		"/",
		gin.WrapF(checkHandler.GetChecks),
	)

	checks.GET(
		"/user/:id",
		gin.WrapF(checkHandler.GetChecksByUserID),
	)

	checks.GET(
		"/:id",
		gin.WrapF(checkHandler.GetCheckByID),
	)

	checks.POST(
		"/",
		gin.WrapF(checkHandler.AddCheck),
	)

	checks.PUT(
		"/:id",
		gin.WrapF(checkHandler.UpdateCheck),
	)

	checks.DELETE(
		"/:id",
		gin.WrapF(checkHandler.RemoveCheck),
	)
}
