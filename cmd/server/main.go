package main

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"FakeDetectionGo/core/clients"
	"FakeDetectionGo/core/database"
	"FakeDetectionGo/core/handlers"
	"FakeDetectionGo/core/repositories"
	"FakeDetectionGo/core/routes"
	"FakeDetectionGo/core/services"
)

func main() {
	if err := database.InitDB(); err != nil {
		log.Fatal(err)
	}

	defer database.CloseDB()

	jwtSecret := os.Getenv("JWT_SECRET")

	if jwtSecret == "" /*|| jwtSecret == "12345"*/ {
		log.Fatal("JWT_SECRET must be configured with a strong secret")
	}

	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:4444",
		},
		AllowCredentials: true,
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
		},
	}))

	// User dependencies

	userRepository := repository.NewUserRepository(
		database.Pool,
	)

	refreshTokenRepository := repository.NewRefreshTokenRepository(
		database.Pool,
	)

	userService := service.NewUserService(
		userRepository,
	)

	authService := service.NewAuthService(
		userRepository,
		refreshTokenRepository,
	)

	userHandler := handlers.NewUserHandler(
		userService,
		authService,
	)
	// Check dependencies

	checkRepository := repository.NewCheckRepository(
		database.Pool,
	)

	generatorURL := os.Getenv("GENERATOR_URL")

	if generatorURL == "" {
		log.Fatal("GENERATOR_URL is not configured")
	}

	generatorClient := clients.NewGeneratorClient(
		generatorURL,
	)

	checkService := service.NewCheckService(
		checkRepository,
		generatorClient,
	)

	checkHandler := handlers.NewCheckHandler(
		checkService,
	)

	// Subscription dependencies

	subscriptionRepository := repository.NewSubscriptionRepository(
		database.Pool,
	)

	subscriptionService := service.NewSubscriptionService(
		subscriptionRepository,
	)

	subscriptionHandler := handlers.NewSubscriptionHandler(
		subscriptionService,
	)

	// Transaction dependencies

	transactionRepository := repository.NewTransactionRepository(
		database.Pool,
	)

	transactionService := service.NewTransactionService(
		transactionRepository,
	)

	transactionHandler := handlers.NewTransactionHandler(
		transactionService,
	)

	// Site token dependencies

	siteTokenRepository := repository.NewSiteTokenRepository(
		database.Pool,
	)

	siteTokenService := service.NewSiteTokenService(
		siteTokenRepository,
	)

	siteTokenHandler := handlers.NewSiteTokenHandler(
		siteTokenService,
	)

	// Routes

	baseRoute := router.Group("/")

	routes.RegisterUserRoutes(
		baseRoute,
		userHandler,
	)

	routes.RegisterCheckRoutes(
		baseRoute,
		checkHandler,
	)

	routes.RegisterTransactionRoutes(
		baseRoute,
		transactionHandler,
	)

	routes.RegisterSubscriptionRoutes(
		baseRoute,
		subscriptionHandler,
	)

	routes.RegisterSiteTokenRoutes(
		baseRoute,
		siteTokenHandler,
	)

	router.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{
			"error": "Route not found",
		})
	})

	log.Println(
		"Server started on http://localhost:8080",
	)

	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
