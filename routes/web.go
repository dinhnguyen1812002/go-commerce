package routes

import (
	"text/template"

	"ecommerce/controllers"
	"ecommerce/middleware"

	"github.com/gin-gonic/gin"
)

// GetTemplateFunctions returns custom template functions
func GetTemplateFunctions() template.FuncMap {
	return template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
		"sub": func(a, b int) int {
			return a - b
		},
		"mul": func(a, b float64) float64 {
			return a * b
		},
		"float64": func(i int) float64 {
			return float64(i)
		},
		"substr": func(s string, start, length int) string {
			if start < 0 || start >= len(s) {
				return ""
			}
			end := start + length
			if end > len(s) {
				end = len(s)
			}
			return s[start:end]
		},
		"sequence": func(start, end int) []int {
			var result []int
			for i := start; i <= end; i++ {
				result = append(result, i)
			}
			return result
		},
		"list": func(items ...string) []string {
			return items
		},
		"gt": func(a, b int) bool {
			return a > b
		},
		"lt": func(a, b int) bool {
			return a < b
		},
		"eq": func(a, b interface{}) bool {
			return a == b
		},
	}
}

func SetupRoutes(r *gin.Engine) {
	// Global middleware for user data
	r.Use(middleware.UserData())

	// Controllers
	homeController := &controllers.HomeController{}
	productController := &controllers.ProductController{}
	cartController := &controllers.CartController{}
	authController := &controllers.AuthController{}
	adminController := &controllers.AdminController{}
	wishlistController := &controllers.WishlistController{}
	userController := &controllers.UserController{}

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

		// Wishlist routes
		protected.GET("/wishlist", wishlistController.Index)
		protected.POST("/wishlist/add", wishlistController.Add)
		protected.POST("/wishlist/toggle", wishlistController.Toggle)
		protected.DELETE("/wishlist/:id", wishlistController.Remove)

		// User profile routes
		protected.GET("/profile", userController.Profile)
		protected.POST("/profile/update", userController.UpdateProfile)
		protected.POST("/profile/change-password", userController.ChangePassword)
		protected.GET("/profile/orders", userController.OrderHistory)
		protected.GET("/profile/orders/:id", userController.OrderDetail)
	}

	// Admin routes
	admin := r.Group("/admin")
	admin.Use(middleware.AuthRequired(), middleware.AdminRequired())
	{
		admin.GET("/", adminController.Dashboard)
		admin.GET("/products", adminController.ProductsIndex)
		admin.GET("/users", adminController.UsersIndex)
		admin.GET("/categories", adminController.CategoriesIndex)
		admin.GET("/categories/new", adminController.NewCategory)
		admin.POST("/categories", adminController.CreateCategory)
		admin.GET("/categories/:id/edit", adminController.EditCategory)
		admin.PUT("/categories/:id", adminController.UpdateCategory)
		admin.DELETE("/categories/:id", adminController.DeleteCategory)
		admin.GET("/orders", adminController.OrdersIndex)
		admin.GET("/orders/:id", adminController.OrderShow)
		admin.POST("/orders/:id/status", adminController.UpdateOrderStatus)
	}
}
