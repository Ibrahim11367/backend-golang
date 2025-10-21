package main

import (
	"log"
	"os"

	"laundry-backend/config"
	"laundry-backend/middleware"
	"laundry-backend/models"
	"laundry-backend/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDatabase()
	config.DB.AutoMigrate(&models.User{}, &models.Service{}, &models.Order{})

	r := gin.Default()

	// Public routes
	auth := r.Group("/api/auth")
	{
		auth.POST("/register", routes.Register)
		auth.POST("/login", routes.Login)
		auth.POST("/logout", routes.Logout)
	}

	// Protected routes
	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())
	{
		services := api.Group("/services")
		{
			services.GET("", routes.GetServices)
			services.POST("", routes.CreateService)
			services.PUT("/:id", routes.UpdateService)
			services.DELETE("/:id", routes.DeleteService)
		}

		orders := api.Group("/orders")
		{
			orders.GET("", routes.GetOrders)
			orders.POST("", routes.CreateOrder)
			orders.PUT("/:id", routes.UpdateOrder)
			orders.DELETE("/:id", routes.DeleteOrder)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("🚀 Server running on http://localhost:%s", port)
	log.Fatal(r.Run(":" + port))
}