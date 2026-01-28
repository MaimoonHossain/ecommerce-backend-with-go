package routes

import (
	"ecommerce-backend/controllers"
	"ecommerce-backend/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all API routes
func SetupRoutes(router *gin.Engine) {
	// API version 1 group
	// All routes will be prefixed with /api/v1
	api := router.Group("/api/v1")
	{
		// Health check endpoint
		// GET /api/v1/health
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status":  "ok",
				"message": "E-commerce API V2 is running",
				"version": "2.0",
			})
		})

		// ==================== AUTH ROUTES ====================
		// These routes don't require authentication
		auth := api.Group("/auth")
		{
			auth.POST("/register", controllers.Register) // Create new account
			auth.POST("/login", controllers.Login)       // Login and get token
			
			// Protected auth routes (require authentication)
			auth.GET("/profile", middleware.AuthMiddleware(), controllers.GetProfile)
			auth.POST("/logout", middleware.AuthMiddleware(), controllers.Logout) // Logout
		}

		// ==================== CATEGORY ROUTES ====================
		categories := api.Group("/categories")
		{
			// Public routes
			categories.GET("", controllers.GetCategories)      // List all categories
			categories.GET("/:id", controllers.GetCategory)    // Get single category
			
			// Admin routes
			categories.POST("", 
				middleware.AuthMiddleware(), 
				middleware.AdminMiddleware(), 
				controllers.CreateCategory,
			)
			categories.PUT("/:id", 
				middleware.AuthMiddleware(), 
				middleware.AdminMiddleware(), 
				controllers.UpdateCategory,
			)
			categories.DELETE("/:id", 
				middleware.AuthMiddleware(), 
				middleware.AdminMiddleware(), 
				controllers.DeleteCategory,
			)
		}

		// ==================== BRAND ROUTES ====================
		brands := api.Group("/brands")
		{
			// Public routes
			brands.GET("", controllers.GetBrands)      // List all brands
			brands.GET("/:id", controllers.GetBrand)   // Get single brand
			
			// Admin routes
			brands.POST("", 
				middleware.AuthMiddleware(), 
				middleware.AdminMiddleware(), 
				controllers.CreateBrand,
			)
			brands.PUT("/:id", 
				middleware.AuthMiddleware(), 
				middleware.AdminMiddleware(), 
				controllers.UpdateBrand,
			)
			brands.DELETE("/:id", 
				middleware.AuthMiddleware(), 
				middleware.AdminMiddleware(), 
				controllers.DeleteBrand,
			)
		}

		// ==================== PRODUCT ROUTES ====================
		products := api.Group("/products")
		{
			// Public routes - anyone can view products
			products.GET("", controllers.GetProducts)     // List all products
			products.GET("/:id", controllers.GetProduct)  // Get single product
			
			// Product reviews
			products.GET("/:id/reviews", controllers.GetProductReviews) // Get product reviews
			
			// Protected routes - only admins can manage products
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

		// ==================== CART ROUTES ====================
		cart := api.Group("/cart")
		cart.Use(middleware.AuthMiddleware())
		{
			cart.GET("", controllers.GetCart)                    // Get current cart
			cart.POST("/items", controllers.AddToCart)           // Add item to cart
			cart.PUT("/items/:id", controllers.UpdateCartItem)   // Update cart item quantity
			cart.DELETE("/items/:id", controllers.RemoveFromCart) // Remove item from cart
			cart.DELETE("", controllers.ClearCart)               // Clear entire cart
			cart.POST("/apply-coupon", controllers.ApplyCoupon)  // Apply coupon code
		}

		// ==================== REVIEW ROUTES ====================
		reviews := api.Group("/reviews")
		{
			// Authenticated routes
			reviews.POST("", middleware.AuthMiddleware(), controllers.CreateReview)
			reviews.PUT("/:id", middleware.AuthMiddleware(), controllers.UpdateReview)
			reviews.DELETE("/:id", middleware.AuthMiddleware(), controllers.DeleteReview)
			reviews.POST("/:id/vote", controllers.VoteReview) // Vote helpful/unhelpful
			
			// Admin routes
			reviews.POST("/:id/moderate", 
				middleware.AuthMiddleware(), 
				middleware.AdminMiddleware(), 
				controllers.ModerateReview,
			)
		}

		// ==================== ORDER ROUTES ====================
		// All order routes require authentication
		orders := api.Group("/orders")
		orders.Use(middleware.AuthMiddleware())
		{
			orders.POST("", controllers.CreateOrder)           // Create new order
			orders.GET("/my-orders", controllers.GetMyOrders)  // Get current user's orders
			orders.GET("/:id", controllers.GetOrder)           // Get specific order
			orders.PUT("/:id/cancel", controllers.CancelOrder) // Cancel order
			
			// Admin-only order routes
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

