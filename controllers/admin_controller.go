package controllers

import (
	"encoding/json"
	//"fmt"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type AdminController struct{}

func (a *AdminController) Dashboard(c *gin.Context) {
	// --- Thống kê tổng quan ---
	var stats struct {
		TotalProducts int64
		TodayOrders   int64
		TodayRevenue  float64
		TotalUsers    int64
	}

	config.DB.Model(&models.Product{}).
		Where("is_active = ?", true).
		Count(&stats.TotalProducts)

	config.DB.Model(&models.User{}).Count(&stats.TotalUsers)

	today := time.Now().Format("2006-01-02")
	config.DB.Model(&models.Order{}).
		Where("DATE(created_at) = ?", today).
		Count(&stats.TodayOrders)

	var todayRevenue struct{ Total float64 }
	config.DB.Model(&models.Order{}).
		Select("COALESCE(SUM(total_amount), 0) as total").
		Where("DATE(created_at) = ? AND status != ?", today, "cancelled").
		Scan(&todayRevenue)
	stats.TodayRevenue = todayRevenue.Total

	// --- Đơn hàng mới nhất ---
	var recentOrders []models.Order
	config.DB.Preload("User").
		Order("created_at DESC").
		Limit(10).
		Find(&recentOrders)

	// --- Dữ liệu biểu đồ doanh thu 7 ngày ---
	var revenueData []float64
	var revenueLabels []string

	for i := 6; i >= 0; i-- {
		date := time.Now().AddDate(0, 0, -i)
		dateStr := date.Format("2006-01-02")
		revenueLabels = append(revenueLabels, date.Format("02/01"))

		var dayRevenue struct{ Total float64 }
		config.DB.Model(&models.Order{}).
			Select("COALESCE(SUM(total_amount), 0) as total").
			Where("DATE(created_at) = ? AND status != ?", dateStr, "cancelled").
			Scan(&dayRevenue)

		revenueData = append(revenueData, dayRevenue.Total)
	}

	// --- Dữ liệu biểu đồ trạng thái đơn hàng ---
	statuses := []string{"pending", "confirmed", "processing", "shipped", "delivered", "cancelled"}
	statusNames := []string{"Chờ xử lý", "Đã xác nhận", "Đang xử lý", "Đã gửi", "Đã giao", "Đã hủy"}

	var orderStatusData []int64
	var orderStatusLabels []string

	for i, status := range statuses {
		var count int64
		config.DB.Model(&models.Order{}).
			Where("status = ?", status).
			Count(&count)

		orderStatusData = append(orderStatusData, count)
		orderStatusLabels = append(orderStatusLabels, statusNames[i])
	}

	// --- Convert sang JSON ---
	revenueDataJSON, _ := json.Marshal(revenueData)
	revenueLabelsJSON, _ := json.Marshal(revenueLabels)
	orderStatusDataJSON, _ := json.Marshal(orderStatusData)
	orderStatusLabelsJSON, _ := json.Marshal(orderStatusLabels)

	// --- Render template ---
	c.HTML(http.StatusOK, "admin/dashboard.html", gin.H{
		"title":        "Dashboard",
		"currentPage":  "dashboard",
		"stats":        stats,
		"recentOrders": recentOrders,
		"chartData": gin.H{
			"revenueData":       template.JS(revenueDataJSON),       // raw JS
			"revenueLabels":     template.JS(revenueLabelsJSON),     // raw JS
			"orderStatusData":   template.JS(orderStatusDataJSON),   // raw JS
			"orderStatusLabels": template.JS(orderStatusLabelsJSON), // raw JS
		},
	})
}

func (a *AdminController) ProductsIndex(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := 20
	offset := (page - 1) * limit

	search := c.Query("search")
	categoryID := c.Query("category")
	status := c.Query("status")

	var products []models.Product
	var total int64

	db := config.DB.Preload("Images").Preload("Category")

	if search != "" {
		db = db.Where("name ILIKE ?", "%"+search+"%")
	}

	if categoryID != "" {
		db = db.Where("category_id = ?", categoryID)
	}

	if status == "active" {
		db = db.Where("is_active = ?", true)
	} else if status == "inactive" {
		db = db.Where("is_active = ?", false)
	}

	db.Model(&models.Product{}).Count(&total)
	db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&products)

	// Get categories for filter
	var categories []models.Category
	config.DB.Where("is_active = ?", true).Find(&categories)

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	c.HTML(http.StatusOK, "admin/products/index.html", gin.H{
		"title":       "Quản lý sản phẩm",
		"currentPage": "products",
		"products":    products,
		"categories":  categories,
		"page":        page,
		"totalPages":  totalPages,
		"total":       total,
		"filters": gin.H{
			"search":   search,
			"category": categoryID,
			"status":   status,
		},
	})
}

func (a *AdminController) UsersIndex(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := 20
	offset := (page - 1) * limit

	search := c.Query("search")
	role := c.Query("role")

	var users []models.User
	var total int64

	db := config.DB

	if search != "" {
		db = db.Where("first_name ILIKE ? OR last_name ILIKE ? OR email ILIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if role != "" {
		db = db.Where("role = ?", role)
	}

	db.Model(&models.User{}).Count(&total)
	db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&users)

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	c.HTML(http.StatusOK, "admin/users/index.html", gin.H{
		"title":       "Quản lý người dùng",
		"currentPage": "users",
		"users":       users,
		"page":        page,
		"totalPages":  totalPages,
		"total":       total,
		"filters": gin.H{
			"search": search,
			"role":   role,
		},
	})
}

// func (a *AdminController) OrdersIndex(c *gin.Context) {
// 	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
// 	limit := 20
// 	offset := (page - 1) * limit

// 	status := c.Query("status")
// 	search := c.Query("search")

// 	var orders []models.Order
// 	var total int64

// 	db := config.DB.Preload("User")

// 	if status != "" {
// 		db = db.Where("status = ?", status)
// 	}

// 	if search != "" {
// 		db = db.Where("order_number ILIKE ?", "%"+search+"%")
// 	}

// 	db.Model(&models.Order{}).Count(&total)
// 	db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&orders)

// 	totalPages := int((total + int64(limit) - 1) / int64(limit))

// 	// Status options for filter dropdown
// 	statusOptions := map[string]string{
// 		"pending":    "Chờ xử lý",
// 		"confirmed":  "Đã xác nhận",
// 		"processing": "Đang xử lý",
// 		"shipped":    "Đã gửi",
// 		"delivered":  "Đã giao",
// 		"cancelled":  "Đã hủy",
// 	}

// 	// Status badges for display
// 	statusBadges := map[string]gin.H{
// 		"pending":    {"label": "Chờ xử lý", "color": "bg-yellow-100 text-yellow-800"},
// 		"confirmed":  {"label": "Đã xác nhận", "color": "bg-blue-100 text-blue-800"},
// 		"processing": {"label": "Đang xử lý", "color": "bg-purple-100 text-purple-800"},
// 		"shipped":    {"label": "Đã gửi", "color": "bg-indigo-100 text-indigo-800"},
// 		"delivered":  {"label": "Đã giao", "color": "bg-green-100 text-green-800"},
// 		"cancelled":  {"label": "Đã hủy", "color": "bg-red-100 text-red-800"},
// 	}

// 	// Payment status badges
// 	paymentBadges := map[string]gin.H{
// 		"pending":   {"label": "Chờ thanh toán", "color": "bg-yellow-100 text-yellow-800"},
// 		"paid":      {"label": "Đã thanh toán", "color": "bg-green-100 text-green-800"},
// 		"failed":    {"label": "Thất bại", "color": "bg-red-100 text-red-800"},
// 		"refunded":  {"label": "Đã hoàn tiền", "color": "bg-gray-100 text-gray-800"},
// 	}

// 	c.HTML(http.StatusOK, "admin/orders/index.html", gin.H{
// 		"title":          "Quản lý đơn hàng",
// 		"currentPage":    "orders",
// 		"orders":         orders,
// 		"page":           page,
// 		"totalPages":     totalPages,
// 		"total":          total,
// 		"statusOptions":  statusOptions,
// 		"statusBadges":   statusBadges,
// 		"paymentBadges":  paymentBadges,
// 		"filters": gin.H{
// 			"status": status,
// 			"search": search,
// 		},
// 	})
// }

// func (a *AdminController) OrderShow(c *gin.Context) {
// 	id := c.Param("id")

// 	var order models.Order
// 	result := config.DB.Preload("User").
// 		Preload("OrderItems").
// 		Preload("OrderItems.Product").
// 		Preload("OrderItems.Product.Images").
// 		First(&order, id)

// 	if result.Error != nil {
// 		c.HTML(http.StatusNotFound, "errors/404.html", gin.H{
// 			"title": "Không tìm thấy đơn hàng",
// 		})
// 		return
// 	}

// 	c.HTML(http.StatusOK, "admin/orders/show.html", gin.H{
// 		"title":       fmt.Sprintf("Đơn hàng #%s", order.OrderNumber),
// 		"currentPage": "orders",
// 		"order":       order,
// 	})
// }

// func (a *AdminController) UpdateOrderStatus(c *gin.Context) {
// 	id := c.Param("id")
// 	status := c.PostForm("status")

// 	var order models.Order
// 	if err := config.DB.First(&order, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy đơn hàng"})
// 		return
// 	}

// 	order.Status = status
// 	if err := config.DB.Save(&order).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật trạng thái"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Đã cập nhật trạng thái đơn hàng"})
// }
