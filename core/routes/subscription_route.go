package routes

import (
	"github.com/gin-gonic/gin"

	"FakeDetectionGo/core/handlers"
	"FakeDetectionGo/core/middleware"
)

func RegisterSubscriptionRoutes(
	router *gin.RouterGroup,
	subscriptionHandler *handlers.SubscriptionHandler,
) {
	subscriptions := router.Group("/subscriptions")

	subscriptions.Use(
		middleware.AuthenticateToken(),
	)

	subscriptions.GET(
		"/",
		gin.WrapF(subscriptionHandler.GetSubscriptions),
	)

	subscriptions.GET(
		"/user/:id",
		gin.WrapF(subscriptionHandler.GetSubscriptionsByUserID),
	)

	subscriptions.GET(
		"/:id",
		gin.WrapF(subscriptionHandler.GetSubscriptionByID),
	)

	subscriptions.POST(
		"/",
		gin.WrapF(subscriptionHandler.AddSubscription),
	)

	subscriptions.PUT(
		"/:id",
		gin.WrapF(subscriptionHandler.UpdateSubscription),
	)

	subscriptions.DELETE(
		"/:id",
		gin.WrapF(subscriptionHandler.DeleteSubscription),
	)
}
