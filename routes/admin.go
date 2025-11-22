package routes

import (
	"ecommerce/controllers"

	"github.com/gin-gonic/gin"
)

func SetupAdminRoutes(router *gin.Engine, adminController *controllers.AdminController) {
	// Admin group with authentication middleware
	admin := router.Group("/admin")
	// Add your authentication middleware here if needed
	// admin.Use(middleware.AdminAuth())
	{
		// Dashboard
		admin.GET("", adminController.Dashboard)

		// Categories
		admin.GET("/categories", adminController.CategoriesIndex)
		admin.GET("/categories/new", adminController.NewCategory)
		admin.POST("/categories", adminController.CreateCategory)
		admin.GET("/categories/:id/edit", adminController.EditCategory)
		admin.PUT("/categories/:id", adminController.UpdateCategory)
		admin.DELETE("/categories/:id", adminController.DeleteCategory)

		// Products
		admin.GET("/products", adminController.ProductsIndex)
		// admin.GET("/products/new", adminController.NewProduct)
		// admin.POST("/products", adminController.CreateProduct)
		// admin.GET("/products/:id/edit", adminController.EditProduct)
		// admin.PUT("/products/:id", adminController.UpdateProduct)
		// admin.DELETE("/products/:id", adminController.DeleteProduct)

		// Users
		admin.GET("/users", adminController.UsersIndex)
		// admin.PUT("/users/:id/status", adminController.UpdateUserStatus)

		// Orders
		admin.GET("/orders", adminController.OrdersIndex)
		admin.GET("/orders/:id", adminController.OrderShow)
		admin.PUT("/orders/:id/status", adminController.UpdateOrderStatus)
	}
}
