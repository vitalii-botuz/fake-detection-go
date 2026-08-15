package routes

import (
	"github.com/gin-gonic/gin"

	"FakeDetectionGo/core/handlers"
	"FakeDetectionGo/core/middleware"
)

func RegisterTransactionRoutes(
	router *gin.RouterGroup,
	transactionHandler *handlers.TransactionHandler,
) {
	transactions := router.Group("/transactions")

	transactions.Use(
		middleware.AuthenticateToken(),
	)

	transactions.POST(
		"/pay",
		gin.WrapF(transactionHandler.PassPayment),
	)

	transactions.GET(
		"/",
		gin.WrapF(transactionHandler.GetTransactions),
	)

	transactions.GET(
		"/user/:id",
		gin.WrapF(transactionHandler.GetTransactionsByUserID),
	)

	transactions.GET(
		"/:id",
		gin.WrapF(transactionHandler.GetTransactionByID),
	)

	transactions.POST(
		"/",
		gin.WrapF(transactionHandler.AddTransaction),
	)

	transactions.PUT(
		"/:id",
		gin.WrapF(transactionHandler.UpdateTransaction),
	)

	transactions.DELETE(
		"/:id",
		gin.WrapF(transactionHandler.DeleteTransaction),
	)
}
