
package routes

import (
	"ecommerce/controllers"
	"ecommerce/middleware"
	
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Controllers
	homeController := &controllers.HomeController{}
	productController := &controllers.ProductController{}
	cartController := &controllers.CartController{}
	authController := &controllers.AuthController{}
	
	// Public routes
	r.GET("/", homeController.Index)
	r.GET("/search", homeController.Search)
	
	// Product routes
	r.GET("/products", productController.Index)
	r.GET("/products/:id", productController.Show)
	r.GET("/categories/:slug", productController.Category)
	
	// Auth routes
	auth := r.Group("/auth")
	{
		auth.GET("/login", authController.LoginForm)
		auth.POST("/login", authController.Login)
		auth.GET("/register", authController.RegisterForm)
		auth.POST("/register", authController.Register)
		auth.POST("/logout", authController.Logout)
	}
	
	// Protected routes
	protected := r.Group("/")
	protected.Use(middleware.AuthRequired())
	{
		// Cart routes
		protected.GET("/cart", cartController.Index)
		protected.POST("/cart/add", cartController.Add)
		protected.PUT("/cart/:id", cartController.Update)
		protected.DELETE("/cart/:id", cartController.Remove)
	}
	
	// Admin routes
	admin := r.Group("/admin")
	admin.Use(middleware.AuthRequired(), middleware.AdminRequired())
	{
		// Admin dashboard and management routes will be added here
	}
}
