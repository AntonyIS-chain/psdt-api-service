package handlers

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/AntonyIS-chain/psdt-api-service/config"
	"github.com/AntonyIS-chain/psdt-api-service/internal/adapters/app/controllers"
	"github.com/AntonyIS-chain/psdt-api-service/internal/core/ports"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func InitGinRoutes(
	apiSvc ports.APIRepository,
	config *config.Config,
) {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// CORS setup
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Origin", "Authorization", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// --- API Controller ---
	apiController := controllers.NewAPIController(apiSvc)

	// --- Welcome and Health Check ---
	router.GET("/v1/api/apis/home", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": "Welcome to PSDT API Service"})
	})

	router.GET("/v1/api/apis/health-check", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": "API Service is healthy"})
	})

	// --- API Routes ---
	apiRoutes := router.Group("/v1/api/apis")
	{
		// CRUD
		apiRoutes.POST("/", apiController.CreateAPI)
		apiRoutes.GET("/", apiController.ListAPIs)
		apiRoutes.GET("/:id", apiController.GetAPIByID)
		apiRoutes.PUT("/:id", apiController.UpdateAPI)
		apiRoutes.DELETE("/:id", apiController.DeleteAPI)

		// Lifecycle
		apiRoutes.POST("/:id/lifecycle", apiController.AddLifecycleEvent)
		apiRoutes.GET("/:id/lifecycle", apiController.ListLifecycleEvents)

		apiRoutes.PUT("/:id/approve", apiController.ApproveAPI)
		apiRoutes.PUT("/:id/reject", apiController.RejectAPI)

	}

	// --- Start Server ---
	log.Println("Starting API service on port", config.SERVER_PORT)
	router.Run(fmt.Sprintf(":%s", config.SERVER_PORT))
}
