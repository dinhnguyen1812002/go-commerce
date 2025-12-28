package routes

import (
	"text/template"

	"ecommerce/controllers"
	"ecommerce/controllers/api"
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
	categoryController := &controllers.CategoryController{}
	wishlistController := &controllers.WishlistController{}
	userController := &controllers.UserController{}
	addressController := &api.AddressController{}
	orderController := &controllers.OrderController{}
	orderHistoryController := &controllers.OrderHistoryController{}
	checkoutController := &controllers.CheckoutController{}
	paymentController := &controllers.PaymentController{}
	voucherController := &controllers.VoucherController{}
	shippingController := &controllers.ShippingController{}
	notificationController := &controllers.NotificationController{}
	inventoryController := &api.InventoryController{}
	// adminOrderController := &api.AdminOrderController{}
	adminShippingController := &controllers.AdminShippingController{}

	// Public routes

	r.GET("/", homeController.Index)
	r.GET("/search", homeController.Search)

	// Product routes
	r.GET("/products", productController.Index)
	r.GET("/products/:slug", productController.Show)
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
		// Checkout routes
		protected.GET("/checkout", checkoutController.Index)
		protected.GET("/checkout/success", checkoutController.Success)

		// Cart routes
		protected.GET("/cart", cartController.Index)
		protected.POST("/cart/add", cartController.Add)
		protected.PUT("/cart/:id", cartController.Update)
		protected.DELETE("/cart/:id", cartController.Remove)
		protected.GET("/cart/count", cartController.GetCartCount)
		protected.POST("/cart/clear", cartController.Clear)
		protected.POST("/cart/merge", cartController.MergeCart)

		// Address routes
		protected.GET("/addresses", addressController.GetAddresses)
		protected.POST("/addresses", addressController.CreateAddress)
		protected.GET("/addresses/:id", addressController.GetAddress)
		protected.PUT("/addresses/:id", addressController.UpdateAddress)
		protected.DELETE("/addresses/:id", addressController.DeleteAddress)
		protected.PUT("/addresses/:id/default", addressController.SetDefaultAddress)

		// Order routes
		protected.POST("/orders", orderController.CreateOrder)
		protected.GET("/orders", orderController.GetOrders)
		protected.GET("/orders/:id", orderController.GetOrder)
		protected.GET("/orders/:id/invoice", orderController.ExportInvoice)
		protected.POST("/orders/:id/cancel", orderController.CancelOrder)
		protected.POST("/orders/:id/reorder", orderController.Reorder)
		protected.GET("/orders/stats", orderController.GetOrderStats)

		// Order history routes
		protected.GET("/order-history", orderHistoryController.GetOrderHistory)
		protected.GET("/order-history/:id", orderHistoryController.GetOrderDetail)
		protected.GET("/order-history/:id/timeline", orderHistoryController.GetOrderTimeline)
		protected.GET("/order-history/stats", orderHistoryController.GetOrderStatistics)
		protected.GET("/order-history/export", orderHistoryController.ExportOrderHistory)
		protected.GET("/order-history/reorderable", orderHistoryController.GetReorderableItems)
		protected.GET("/order-history/favorites", orderHistoryController.GetFavoriteProducts)

		// Payment routes
		protected.POST("/payments", paymentController.CreatePayment)
		protected.GET("/payments/:id", paymentController.GetPaymentStatus)
		protected.POST("/payments/vnpay/callback", paymentController.VNPayCallback)
		protected.POST("/payments/momo/callback", paymentController.MoMoCallback)
		protected.POST("/payments/zalopay/callback", paymentController.ZaloPayCallback)

		// Voucher routes
		protected.POST("/vouchers/validate", voucherController.ValidateVoucher)
		protected.POST("/vouchers/apply", voucherController.ApplyVoucher)
		protected.DELETE("/vouchers/:order_id/:voucher_id", voucherController.RemoveVoucher)
		protected.GET("/vouchers/:order_id", voucherController.GetOrderVouchers)
		protected.GET("/vouchers/available", voucherController.GetUserVouchers)

		// Shipping routes
		protected.GET("/shipping/provinces", shippingController.GetProvinces)
		protected.GET("/shipping/districts/:province_id", shippingController.GetDistricts)
		protected.GET("/shipping/wards/:district_id", shippingController.GetWards)
		protected.POST("/shipping/calculate-fee", shippingController.CalculateShippingFee)
		protected.GET("/shipping/methods", shippingController.GetShippingMethods)

		// Notification routes
		protected.GET("/notifications", notificationController.GetNotifications)
		protected.PUT("/notifications/:id/read", notificationController.MarkAsRead)
		protected.PUT("/notifications/read-all", notificationController.MarkAllAsRead)
		protected.GET("/notifications/unread-count", notificationController.GetUnreadCount)
		protected.GET("/notifications/settings", notificationController.GetNotificationSettings)
		protected.PUT("/notifications/settings", notificationController.UpdateNotificationSettings)

		// Wishlist routes
		protected.GET("/wishlist", wishlistController.Index)
		protected.POST("/wishlist/add", wishlistController.Add)
		protected.POST("/wishlist/toggle", wishlistController.Toggle)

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
		admin.GET("/products/create", adminController.NewProduct)
		admin.POST("/products", adminController.CreateProduct)
		admin.GET("/products/:id/edit", adminController.EditProduct)
		admin.PUT("/products/:id", adminController.UpdateProduct)
		admin.DELETE("/products/:id", adminController.DeleteProduct)
		admin.POST("/products/bulk-update", adminController.BulkUpdateProducts)
		admin.GET("/products/export", adminController.ExportProducts)
		admin.GET("/users", adminController.UsersIndex)

		// Category routes
		admin.GET("/categories", categoryController.Index)
		admin.GET("/categories/new", categoryController.New)
		admin.POST("/categories", categoryController.Create)
		admin.GET("/categories/:id/edit", categoryController.Edit)
		admin.PUT("/categories/:id", categoryController.Update)
		admin.DELETE("/categories/:id", categoryController.Delete)
		admin.POST("/categories/bulk-update", categoryController.BulkUpdate)
		admin.GET("/categories/export", categoryController.Export)

		admin.GET("/orders", adminController.OrdersIndex)
		admin.GET("/orders/:id", adminController.OrderShow)
		admin.POST("/orders/:id/status", adminController.UpdateOrderStatus)
		admin.GET("/orders/:id/invoice", adminController.AdminExportInvoice)
		admin.GET("/invoices", adminController.InvoicesIndex)

		// Admin order management routes
		// admin.GET("/orders-management", adminOrderController.GetOrders)
		// admin.GET("/orders-management/:id", adminOrderController.GetOrder)
		// admin.PUT("/orders-management/:id", adminOrderController.UpdateOrder)
		// admin.POST("/orders-management/:id/status", adminOrderController.UpdateOrderStatus)
		// admin.DELETE("/orders-management/:id", adminOrderController.DeleteOrder)
		// admin.GET("/orders-management/stats", adminOrderController.GetOrderStatistics)
		// admin.GET("/orders-management/top-products", adminOrderController.GetTopSellingProducts)
		// admin.POST("/orders-management/bulk-status", adminOrderController.BulkUpdateStatus)
		// admin.GET("/orders-management/export", adminOrderController.ExportOrders)
		// admin.GET("/orders-management/:id/invoice", adminOrderController.ExportInvoice)
		// admin.POST("/orders-management/bulk-invoice", adminOrderController.ExportBulkInvoices)
		// admin.GET("/orders-management/:id/notes", adminOrderController.GetOrderNotes)
		// admin.PUT("/orders-management/:id/notes", adminOrderController.UpdateOrderNotes)

		// Voucher management routes
		admin.GET("/vouchers", voucherController.Index)
		admin.POST("/vouchers", voucherController.Create)
		admin.PUT("/vouchers/:id", voucherController.Update)
		admin.DELETE("/vouchers/:id", voucherController.Delete)

		// Inventory management routes
		admin.POST("/inventory/lock-stock", inventoryController.LockStock)
		admin.POST("/inventory/release-stock/:order_id", inventoryController.ReleaseStock)
		admin.POST("/inventory/consume-stock/:order_id", inventoryController.ConsumeStock)
		admin.POST("/inventory/restore-stock/:order_id", inventoryController.RestoreStock)
		admin.GET("/inventory/stock-status/:product_id", inventoryController.GetStockStatus)
		admin.GET("/inventory/expired-locks", inventoryController.GetExpiredLocks)
		admin.POST("/inventory/cleanup-expired", inventoryController.CleanupExpiredLocks)
		admin.GET("/inventory/report", inventoryController.GetInventoryReport)
		admin.PUT("/inventory/products/:product_id/stock", inventoryController.UpdateProductStock)
		admin.POST("/inventory/bulk-update-stock", inventoryController.BatchUpdateStock)

		// Notification management routes
		admin.POST("/notifications/send", notificationController.SendOrderNotification)
		admin.GET("/notifications/templates", notificationController.GetNotificationTemplates)
		admin.POST("/notifications/templates", notificationController.CreateNotificationTemplate)
		admin.POST("/notifications/bulk-send", notificationController.SendBulkNotification)

		// Shipping method management routes
		admin.GET("/shipping", adminShippingController.Index)
		admin.GET("/shipping/new", adminShippingController.New)
		admin.POST("/shipping", adminShippingController.Create)
		admin.GET("/shipping/:id/edit", adminShippingController.Edit)
		admin.PUT("/shipping/:id", adminShippingController.Update)
		admin.DELETE("/shipping/:id", adminShippingController.Delete)
		admin.POST("/shipping/:id/toggle", adminShippingController.ToggleActive)
	}
}
