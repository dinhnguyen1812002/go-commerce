package controllers

import (
	"ecommerce/config"
	"ecommerce/models"
	"encoding/json"
	"fmt"
	"time"

	//"fmt"
	"html/template"
	"net/http"
	"strconv"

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
	u, _ := c.Get("user")
	tmpl, err := template.ParseFiles(
		"templates/admin/base.html",
		"templates/admin/dashboard.html",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error loading template: " + err.Error()})
		return
	}

	c.Status(http.StatusOK)
	err = tmpl.ExecuteTemplate(c.Writer, "admin-base", gin.H{
		"title":        "Dashboard",
		"stats":        stats,
		"recentOrders": recentOrders,
		"user":         u,
		"chartData": gin.H{
			"revenueData":       template.JS(revenueDataJSON),       // raw JS
			"revenueLabels":     template.JS(revenueLabelsJSON),     // raw JS
			"orderStatusData":   template.JS(orderStatusDataJSON),   // raw JS
			"orderStatusLabels": template.JS(orderStatusLabelsJSON), // raw JS
		},
	})
}

// sequence returns a sequence of integers from start to end
func sequence(start, end int) []int {
	var seq []int
	for i := start; i <= end; i++ {
		seq = append(seq, i)
	}
	return seq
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

	u, _ := c.Get("user")
	// Create a new template with our custom functions
	tmpl := template.New("products").Funcs(template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
		"sub": func(a, b int) int {
			return a - b
		},
		"sequence": func(start, end int) []int {
			return sequence(start, end)
		},
	})

	tmpl, err := tmpl.ParseFiles(
		"templates/admin/base.html",
		"templates/admin/products/index.html",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error loading template: " + err.Error()})
		return
	}

	c.Status(http.StatusOK)
	err = tmpl.ExecuteTemplate(c.Writer, "admin-base", gin.H{
		"title":       "Quản lý sản phẩm",
		"currentPage": "products",
		"products":    products,
		"categories":  categories,
		"page":        page,
		"totalPages":  totalPages,
		"total":       total,
		"user":        u,
		"filters": gin.H{
			"search":   search,
			"category": categoryID,
			"status":   status,
		},
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error rendering template: " + err.Error()})
	}
}

// CategoriesIndex handles GET /admin/categories
func (a *AdminController) CategoriesIndex(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := 10
	offset := (page - 1) * limit

	var categories []models.Category
	var total int64

	db := config.DB

	// Count total records
	db.Model(&models.Category{}).Count(&total)

	// Get paginated categories
	db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&categories)

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	u, _ := c.Get("user")

	tmpl := template.New("categories").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
		"sequence": func(start, end int) []int {
			return sequence(start, end)
		},
	})

	tmpl, err := tmpl.ParseFiles(
		"templates/admin/base.html",
		"templates/admin/categories/index.html",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error loading template: " + err.Error()})
		return
	}

	c.Status(http.StatusOK)
	err = tmpl.ExecuteTemplate(c.Writer, "admin-base", gin.H{
		"title":       "Quản lý danh mục",
		"currentPage": "categories",
		"categories":  categories,
		"page":        page,
		"totalPages":  totalPages,
		"total":       total,
		"user":        u,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error rendering template: " + err.Error()})
	}
}

// NewCategory handles GET /admin/categories/new
func (a *AdminController) NewCategory(c *gin.Context) {
	var categories []models.Category
	config.DB.Where("parent_id IS NULL").Find(&categories)

	tmpl := template.New("category_form").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
	})

	tmpl, err := tmpl.ParseFiles(
		"templates/admin/base.html",
		"templates/admin/categories/form.html",
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error loading template: " + err.Error()})
		return
	}

	c.Status(http.StatusOK)
	err = tmpl.ExecuteTemplate(c.Writer, "admin-base", gin.H{
		"title":      "Thêm danh mục mới",
		"category":   models.Category{},
		"categories": categories,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error rendering template: " + err.Error()})
	}
}

// EditCategory handles GET /admin/categories/:id/edit
func (a *AdminController) EditCategory(c *gin.Context) {
	id := c.Param("id")
	var category models.Category

	if err := config.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Danh mục không tồn tại"})
		return
	}

	var categories []models.Category
	config.DB.Where("id != ? AND (parent_id IS NULL OR parent_id = 0)", id).Find(&categories)

	tmpl := template.New("category_form").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
	})

	tmpl, err := tmpl.ParseFiles(
		"templates/admin/base.html",
		"templates/admin/categories/form.html",
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error loading template: " + err.Error()})
		return
	}

	c.Status(http.StatusOK)
	err = tmpl.ExecuteTemplate(c.Writer, "admin-base", gin.H{
		"title":      "Chỉnh sửa danh mục",
		"category":   category,
		"categories": categories,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error rendering template: " + err.Error()})
	}
}

// CreateCategory handles POST /admin/categories
func (a *AdminController) CreateCategory(c *gin.Context) {
	var input struct {
		Name        string `form:"name" binding:"required"`
		Slug        string `form:"slug"`
		ParentID    uint   `form:"parent_id"`
		Description string `form:"description"`
		IsActive    bool   `form:"is_active"`
	}

	if err := c.ShouldBind(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Handle file upload
	file, err := c.FormFile("image")
	var imagePath string

	if err == nil {
		// Save the uploaded file
		dst := "static/uploads/categories/" + file.Filename
		if err := c.SaveUploadedFile(file, dst); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save image"})
			return
		}
		imagePath = "/" + dst
	}

	// Create category
	category := models.Category{
		Name:        input.Name,
		Slug:        input.Slug,
		Description: input.Description,
		Image:       imagePath,
		IsActive:    input.IsActive,
	}

	if input.ParentID > 0 {
		category.ParentID = &input.ParentID
	}

	if err := config.DB.Create(&category).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create category"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"message":  "Category created successfully",
		"redirect": "/admin/categories",
	})
}

// UpdateCategory handles PUT /admin/categories/:id
func (a *AdminController) UpdateCategory(c *gin.Context) {
	id := c.Param("id")
	var category models.Category

	if err := config.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}

	var input struct {
		Name        string `form:"name" binding:"required"`
		Slug        string `form:"slug"`
		ParentID    uint   `form:"parent_id"`
		Description string `form:"description"`
		IsActive    bool   `form:"is_active"`
	}

	if err := c.ShouldBind(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Handle file upload
	file, err := c.FormFile("image")
	if err == nil {
		// Save the uploaded file
		dst := "static/uploads/categories/" + file.Filename
		if err := c.SaveUploadedFile(file, dst); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save image"})
			return
		}
		category.Image = "/" + dst
	}

	// Update category
	category.Name = input.Name
	category.Slug = input.Slug
	category.Description = input.Description
	category.IsActive = input.IsActive

	if input.ParentID > 0 {
		category.ParentID = &input.ParentID
	} else {
		category.ParentID = nil
	}

	if err := config.DB.Save(&category).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update category"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"message":  "Category updated successfully",
		"redirect": "/admin/categories",
	})
}

// DeleteCategory handles DELETE /admin/categories/:id
func (a *AdminController) DeleteCategory(c *gin.Context) {
	id := c.Param("id")

	// Check if category exists
	var category models.Category
	if err := config.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}

	// Check if category has products
	var count int64
	config.DB.Model(&models.Product{}).Where("category_id = ?", id).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot delete category with products"})
		return
	}

	// Delete category
	if err := config.DB.Delete(&category).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete category"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Category deleted successfully",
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

	u, _ := c.Get("user")
	// Create a new template with our custom functions
	tmpl := template.New("users").Funcs(template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
		"sub": func(a, b int) int {
			return a - b
		},
		"substr": func(s string, start, length int) string {
			runes := []rune(s)
			runeLen := len(runes)
			if start < 0 || start >= runeLen {
				return ""
			}
			end := start + length
			if end > runeLen {
				end = runeLen
			}
			return string(runes[start:end])
		},
		"sequence": func(start, end int) []int {
			return sequence(start, end)
		},
	})

	tmpl, err := tmpl.ParseFiles(
		"templates/admin/base.html",
		"templates/admin/users/index.html",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error loading template: " + err.Error()})
		return
	}

	c.Status(http.StatusOK)
	err = tmpl.ExecuteTemplate(c.Writer, "admin-base", gin.H{
		"title":       "Quản lý người dùng",
		"currentPage": "users",
		"users":       users,
		"page":        page,
		"totalPages":  totalPages,
		"total":       total,
		"user":        u,
		"filters": gin.H{
			"search": search,
			"role":   role,
		},
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error rendering template: " + err.Error()})
	}
}

func (a *AdminController) OrdersIndex(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := 20
	offset := (page - 1) * limit

	status := c.Query("status")
	search := c.Query("search")

	var orders []models.Order
	var total int64

	db := config.DB.Preload("User")

	if status != "" {
		db = db.Where("status = ?", status)
	}

	if search != "" {
		db = db.Where("order_number ILIKE ?", "%"+search+"%")
	}

	db.Model(&models.Order{}).Count(&total)
	db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&orders)

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	// Status options for filter dropdown
	statusOptions := map[string]string{
		"pending":    "Chờ xử lý",
		"confirmed":  "Đã xác nhận",
		"processing": "Đang xử lý",
		"shipped":    "Đã gửi",
		"delivered":  "Đã giao",
		"cancelled":  "Đã hủy",
	}

	// Status badges for display
	statusBadges := map[string]gin.H{
		"pending":    {"label": "Chờ xử lý", "color": "bg-yellow-100 text-yellow-800"},
		"confirmed":  {"label": "Đã xác nhận", "color": "bg-blue-100 text-blue-800"},
		"processing": {"label": "Đang xử lý", "color": "bg-purple-100 text-purple-800"},
		"shipped":    {"label": "Đã gửi", "color": "bg-indigo-100 text-indigo-800"},
		"delivered":  {"label": "Đã giao", "color": "bg-green-100 text-green-800"},
		"cancelled":  {"label": "Đã hủy", "color": "bg-red-100 text-red-800"},
	}

	// Payment status badges
	paymentBadges := map[string]gin.H{
		"pending":  {"label": "Chờ thanh toán", "color": "bg-yellow-100 text-yellow-800"},
		"paid":     {"label": "Đã thanh toán", "color": "bg-green-100 text-green-800"},
		"failed":   {"label": "Thất bại", "color": "bg-red-100 text-red-800"},
		"refunded": {"label": "Đã hoàn tiền", "color": "bg-gray-100 text-gray-800"},
	}

	u, _ := c.Get("user")
	c.HTML(http.StatusOK, "admin/orders/index", gin.H{
		"title":         "Quản lý đơn hàng",
		"currentPage":   "orders",
		"orders":        orders,
		"page":          page,
		"totalPages":    totalPages,
		"total":         total,
		"user":          u,
		"statusOptions": statusOptions,
		"statusBadges":  statusBadges,
		"paymentBadges": paymentBadges,
		"filters": gin.H{
			"status": status,
			"search": search,
		},
	})
}

func (a *AdminController) OrderShow(c *gin.Context) {
	id := c.Param("id")

	var order models.Order
	result := config.DB.Preload("User").
		Preload("OrderItems").
		Preload("OrderItems.Product").
		Preload("OrderItems.Product.Images").
		First(&order, id)

	if result.Error != nil {
		c.HTML(http.StatusNotFound, "errors/404.", gin.H{
			"title": "Không tìm thấy đơn hàng",
		})
		return
	}

	u, _ := c.Get("user")
	c.HTML(http.StatusOK, "admin/orders/show", gin.H{
		"title":       fmt.Sprintf("Đơn hàng #%s", order.OrderNumber),
		"currentPage": "orders",
		"order":       order,
		"user":        u,
	})
}

func (a *AdminController) UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")
	status := c.PostForm("status")

	var order models.Order
	if err := config.DB.First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy đơn hàng"})
		return
	}

	order.Status = status
	if err := config.DB.Save(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật trạng thái"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Đã cập nhật trạng thái đơn hàng"})
}
