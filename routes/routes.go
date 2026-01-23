package routes

import (
	"ecommerce-backend/controllers"
	"ecommerce-backend/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	api := router.Group("/api/v1")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status":  "ok",
				"message": "E-commerce API is running",
			})
		})

		auth := api.Group("/auth")
		{
			auth.POST("/register", controllers.Register)
			auth.POST("/login", controllers.Login)
			auth.GET("/profile", middleware.AuthMiddleware(), controllers.GetProfile)
			auth.GET("/logout", middleware.AuthMiddleware(), controllers.Logout)
		}

		products := api.Group("/products")
		{
			products.GET("", controllers.GetProducts)
			products.GET("/:id", controllers.GetProduct)
			
			products.POST("",
			middleware.AuthMiddleware(),
			middleware.AdminMiddleware(),
			controllers.CreateProduct,
			)
			products.PUT("/:id", 
				middleware.AuthMiddleware(), 
				middleware.AdminMiddleware(), 
				controllers.UpdateProduct,
			)
			products.DELETE("/:id", 
				middleware.AuthMiddleware(), 
				middleware.AdminMiddleware(), 
				controllers.DeleteProduct,
			)
		}

		orders := api.Group("/orders")
		orders.Use(middleware.AuthMiddleware())
		{
			orders.POST("", controllers.CreateOrder)
			orders.GET("/my-orders", controllers.GetMyOrders)  // Get current user's orders
			orders.GET("/:id", controllers.GetOrder)           // Get specific order
			orders.PUT("/:id/cancel", controllers.CancelOrder) // Cancel order

			orders.GET("/",
			middleware.AdminMiddleware(),
			controllers.GetAllOrders,
		  )
			orders.PUT("/:id/status", 
				middleware.AdminMiddleware(), 
				controllers.UpdateOrderStatus,
			)
		}
	}
}