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

		// Products
		admin.GET("/products", adminController.ProductsIndex)
		admin.GET("/products/new", adminController.NewProduct)
		admin.POST("/products", adminController.CreateProduct)
		admin.GET("/products/:id/edit", adminController.EditProduct)
		admin.PUT("/products/:id", adminController.UpdateProduct)
		admin.DELETE("/products/:id", adminController.DeleteProduct)
		admin.POST("/products/bulk-update", adminController.BulkUpdateProducts)
		admin.GET("/products/export", adminController.ExportProducts)

		// Users
		admin.GET("/users", adminController.UsersIndex)
		// admin.PUT("/users/:id/status", adminController.UpdateUserStatus)

		// Orders
		admin.GET("/orders", adminController.OrdersIndex)
		admin.GET("/orders/:id", adminController.OrderShow)
		admin.PUT("/orders/:id/status", adminController.UpdateOrderStatus)
	}
}

func SetupCategoryRoutes(router *gin.Engine, categoryController *controllers.CategoryController) {
	// Category routes
	admin := router.Group("/admin")
	// Add your authentication middleware here if needed
	// admin.Use(middleware.AdminAuth())
	{
		// Categories
		admin.GET("/categories", categoryController.Index)
		admin.GET("/categories/new", categoryController.New)
		admin.POST("/categories", categoryController.Create)
		admin.GET("/categories/:id/edit", categoryController.Edit)
		admin.PUT("/categories/:id", categoryController.Update)
		admin.DELETE("/categories/:id", categoryController.Delete)
		// admin.POST("/categories/bulk-update", categoryController.BulkUpdate)
		// admin.GET("/categories/export", categoryController.Export)
	}
}
