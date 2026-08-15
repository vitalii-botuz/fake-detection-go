package routes

import (
	"github.com/gin-gonic/gin"

	"FakeDetectionGo/core/handlers"
	"FakeDetectionGo/core/middleware"
)

func RegisterUserRoutes(
	router *gin.RouterGroup,
	userHandler *handlers.UserHandler,
) {

	users := router.Group("/users")

	// -------------------------
	// Public authentication
	// -------------------------

	users.POST(
		"/",
		gin.WrapF(userHandler.RegisterUser),
	)

	users.POST(
		"/login",
		gin.WrapF(userHandler.LoginUser),
	)

	users.POST(
		"/refresh",
		gin.WrapF(userHandler.RefreshToken),
	)

	users.POST(
		"/logout",
		gin.WrapF(userHandler.Logout),
	)

	// -------------------------
	// Authenticated routes
	// -------------------------

	protected := users.Group("/")

	protected.Use(
		middleware.AuthenticateToken(),
	)

	// Only admins can see all users.
	protected.GET(
		"/",
		middleware.RequireRole("admin"),
		gin.WrapF(userHandler.GetUsers),
	)

	// Only admins can search users by email.
	protected.GET(
		"/email/:email",
		middleware.RequireRole("admin"),
		gin.WrapF(userHandler.GetUserByEmail),
	)

	// User can access only himself.
	protected.GET(
		"/:id",
		middleware.RequireOwnership(),
		gin.WrapF(userHandler.GetUserByID),
	)

	protected.PUT(
		"/:id",
		middleware.RequireOwnership(),
		gin.WrapF(userHandler.UpdateUser),
	)

	protected.DELETE(
		"/:id",
		middleware.RequireOwnership(),
		gin.WrapF(userHandler.RemoveUser),
	)
}
