package controllers

import (
	"ecommerce/config"
	"ecommerce/models"
	"ecommerce/services"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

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

// NewProduct handles GET /admin/products/create
func (a *AdminController) NewProduct(c *gin.Context) {
	var categories []models.Category
	config.DB.Where("is_active = ?", true).Find(&categories)

	u, _ := c.Get("user")
	tmpl := template.New("product_form").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
	})

	tmpl, err := tmpl.ParseFiles(
		"templates/admin/base.html",
		"templates/admin/products/form.html",
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error loading template: " + err.Error()})
		return
	}

	c.Status(http.StatusOK)
	err = tmpl.ExecuteTemplate(c.Writer, "admin-base", gin.H{
		"title":      "Thêm sản phẩm mới",
		"product":    models.Product{},
		"categories": categories,
		"user":       u,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error rendering template: " + err.Error()})
	}
}

// CreateProduct handles POST /admin/products
func (a *AdminController) CreateProduct(c *gin.Context) {
	var input struct {
		Name        string  `form:"name" binding:"required"`
		Description string  `form:"description"`
		Price       float64 `form:"price" binding:"required,min=0"`
		SalePrice   float64 `form:"sale_price"`
		SKU         string  `form:"sku"`
		CategoryID  uint    `form:"category_id" binding:"required"`
		Stock       int     `form:"stock"`
		IsActive    bool    `form:"is_active"`
		IsFeatured  bool    `form:"is_featured"`
		Weight      float64 `form:"weight"`
		Dimensions  string  `form:"dimensions"`
		MetaTitle   string  `form:"meta_title"`
		MetaDesc    string  `form:"meta_description"`
	}

	if err := c.ShouldBind(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate slug from name if not provided
	slug := c.PostForm("slug")
	if slug == "" {
		slug = strings.ToLower(strings.ReplaceAll(input.Name, " ", "-"))
		// Remove special characters
		slug = regexp.MustCompile(`[^a-zA-Z0-9-]`).ReplaceAllString(slug, "")
	}

	// Check if SKU is unique
	if input.SKU != "" {
		var existingProduct models.Product
		if err := config.DB.Where("sku = ?", input.SKU).First(&existingProduct).Error; err == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "SKU đã tồn tại"})
			return
		}
	}

	// Create product
	product := models.Product{
		Name:            input.Name,
		Slug:            slug,
		Description:     input.Description,
		Price:           input.Price,
		SalePrice:       input.SalePrice,
		SKU:             input.SKU,
		Stock:           input.Stock,
		IsActive:        input.IsActive,
		IsFeatured:      input.IsFeatured,
		Weight:          input.Weight,
		Dimensions:      input.Dimensions,
		MetaTitle:       input.MetaTitle,
		MetaDescription: input.MetaDesc,
		CategoryID:      input.CategoryID,
	}

	if err := config.DB.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tạo sản phẩm"})
		return
	}

	// Handle image uploads
	form, err := c.MultipartForm()
	if err == nil && form.File["images"] != nil {
		files := form.File["images"]
		for _, file := range files {
			// Save the uploaded file
			dst := "static/uploads/products/" + file.Filename
			if err := c.SaveUploadedFile(file, dst); err != nil {
				continue // Skip failed uploads
			}

			// Create product image record
			productImage := models.ProductImage{
				ProductID: product.ID,
				ImageURL:  "/" + dst,
				AltText:   input.Name,
			}

			// Set primary image for first image
			if len(product.Images) == 0 {
				productImage.IsPrimary = true
			}

			config.DB.Create(&productImage)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"message":  "Sản phẩm đã được tạo thành công",
		"redirect": "/admin/products",
	})
}

// EditProduct handles GET /admin/products/:id/edit
func (a *AdminController) EditProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	if err := config.DB.Preload("Images").First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sản phẩm không tồn tại"})
		return
	}

	var categories []models.Category
	config.DB.Where("is_active = ?", true).Find(&categories)

	u, _ := c.Get("user")
	tmpl := template.New("product_form").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
	})

	tmpl, err := tmpl.ParseFiles(
		"templates/admin/base.html",
		"templates/admin/products/form.html",
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error loading template: " + err.Error()})
		return
	}

	c.Status(http.StatusOK)
	err = tmpl.ExecuteTemplate(c.Writer, "admin-base", gin.H{
		"title":      "Chỉnh sửa sản phẩm",
		"product":    product,
		"categories": categories,
		"user":       u,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error rendering template: " + err.Error()})
	}
}

// UpdateProduct handles PUT /admin/products/:id
func (a *AdminController) UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var product models.Product

	if err := config.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sản phẩm không tồn tại"})
		return
	}

	var input struct {
		Name        string  `form:"name" binding:"required"`
		Description string  `form:"description"`
		Price       float64 `form:"price" binding:"required,min=0"`
		SalePrice   float64 `form:"sale_price"`
		SKU         string  `form:"sku"`
		CategoryID  uint    `form:"category_id" binding:"required"`
		Stock       int     `form:"stock"`
		IsActive    bool    `form:"is_active"`
		IsFeatured  bool    `form:"is_featured"`
		Weight      float64 `form:"weight"`
		Dimensions  string  `form:"dimensions"`
		MetaTitle   string  `form:"meta_title"`
		MetaDesc    string  `form:"meta_description"`
	}

	if err := c.ShouldBind(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate slug from name if not provided
	slug := c.PostForm("slug")
	if slug == "" {
		slug = strings.ToLower(strings.ReplaceAll(input.Name, " ", "-"))
		slug = regexp.MustCompile(`[^a-zA-Z0-9-]`).ReplaceAllString(slug, "")
	}

	// Check if SKU is unique (excluding current product)
	if input.SKU != "" && input.SKU != product.SKU {
		var existingProduct models.Product
		if err := config.DB.Where("sku = ? AND id != ?", input.SKU, id).First(&existingProduct).Error; err == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "SKU đã tồn tại"})
			return
		}
	}

	// Update product
	product.Name = input.Name
	product.Slug = slug
	product.Description = input.Description
	product.Price = input.Price
	product.SalePrice = input.SalePrice
	product.SKU = input.SKU
	product.Stock = input.Stock
	product.IsActive = input.IsActive

	product.IsFeatured = input.IsFeatured
	product.Weight = input.Weight
	product.Dimensions = input.Dimensions
	product.MetaTitle = input.MetaTitle
	product.MetaDescription = input.MetaDesc
	product.CategoryID = input.CategoryID

	if err := config.DB.Save(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật sản phẩm"})
		return
	}

	// Handle image uploads (add new images)
	form, err := c.MultipartForm()
	if err == nil && form.File["images"] != nil {
		files := form.File["images"]
		for _, file := range files {
			// Save the uploaded file
			dst := "static/uploads/products/" + file.Filename
			if err := c.SaveUploadedFile(file, dst); err != nil {
				continue
			}

			// Create product image record
			productImage := models.ProductImage{
				ProductID: product.ID,
				ImageURL:  "/" + dst,
				AltText:   input.Name,
			}

			config.DB.Create(&productImage)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"message":  "Sản phẩm đã được cập nhật thành công",
		"redirect": "/admin/products",
	})
}

// DeleteProduct handles DELETE /admin/products/:id
func (a *AdminController) DeleteProduct(c *gin.Context) {
	id := c.Param("id")

	// Check if product exists
	var product models.Product
	if err := config.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sản phẩm không tồn tại"})
		return
	}

	// Check if product has orders
	var count int64
	config.DB.Model(&models.OrderItem{}).Where("product_id = ?", id).Count(&count)
	if count > 0 {
		// Soft delete - mark as inactive instead of hard delete
		product.IsActive = false
		if err := config.DB.Save(&product).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể vô hiệu hóa sản phẩm"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Sản phẩm đã được vô hiệu hóa (do có đơn hàng liên quan)",
		})
		return
	}

	// Hard delete if no orders
	if err := config.DB.Delete(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể xóa sản phẩm"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Sản phẩm đã được xóa thành công",
	})
}

// BulkUpdateProducts handles POST /admin/products/bulk-update
func (a *AdminController) BulkUpdateProducts(c *gin.Context) {
	action := c.PostForm("action")
	ids := c.PostFormArray("ids[]")

	if len(ids) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Không có sản phẩm nào được chọn"})
		return
	}

	switch action {
	case "activate":
		config.DB.Model(&models.Product{}).Where("id IN ?", ids).Update("is_active", true)
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Đã kích hoạt các sản phẩm đã chọn"})
	case "deactivate":
		config.DB.Model(&models.Product{}).Where("id IN ?", ids).Update("is_active", false)
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Đã vô hiệu hóa các sản phẩm đã chọn"})
	case "delete":
		// Check if any products have orders
		var count int64
		config.DB.Model(&models.OrderItem{}).Where("product_id IN ?", ids).Count(&count)
		if count > 0 {
			// Soft delete
			config.DB.Model(&models.Product{}).Where("id IN ?", ids).Update("is_active", false)
			c.JSON(http.StatusOK, gin.H{"success": true, "message": "Đã vô hiệu hóa các sản phẩm (do có đơn hàng liên quan)"})
		} else {
			// Hard delete
			config.DB.Where("id IN ?", ids).Delete(&models.Product{})
			c.JSON(http.StatusOK, gin.H{"success": true, "message": "Đã xóa các sản phẩm đã chọn"})
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Hành động không hợp lệ"})
	}
}

// ExportProducts handles GET /admin/products/export
func (a *AdminController) ExportProducts(c *gin.Context) {
	format := c.Query("format")
	if format == "" {
		format = "csv"
	}

	var products []models.Product
	db := config.DB.Preload("Category")

	// Apply filters
	search := c.Query("search")
	categoryID := c.Query("category")
	status := c.Query("status")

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

	db.Find(&products)

	if format == "csv" {
		c.Header("Content-Type", "text/csv")
		c.Header("Content-Disposition", "attachment; filename=products.csv")

		// Write CSV header
		c.Writer.WriteString("ID,Name,SKU,Category,Price,Stock,Status,Created At\n")

		// Write data
		for _, product := range products {
			status := "Inactive"
			if product.IsActive {
				status = "Active"
			}
			categoryName := ""
			if product.Category.Name != "" {
				categoryName = product.Category.Name
			}
			c.Writer.WriteString(fmt.Sprintf("%d,%s,%s,%s,%.2f,%d,%s,%s\n",
				product.ID,
				product.Name,
				product.SKU,
				categoryName,
				product.Price,
				product.Stock,
				status,
				product.CreatedAt.Format("2006-01-02 15:04:05")))
		}
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Định dạng không được hỗ trợ"})
	}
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

// OrdersIndex - Danh sách đơn hàng (chuẩn như ProductsIndex, UsersIndex)
func (a *AdminController) OrdersIndex(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	limit := 20
	offset := (page - 1) * limit

	status := c.Query("status")
	search := c.Query("search")
	paymentStatus := c.Query("payment_status") // Thêm filter thanh toán

	var orders []models.Order
	var total int64

	db := config.DB.Preload("User")

	if status != "" {
		db = db.Where("status = ?", status)
	}
	if paymentStatus != "" {
		db = db.Where("payment_status = ?", paymentStatus)
	}
	if search != "" {
		term := "%" + search + "%"
		db = db.Where("order_number ILIKE ? OR shipping_phone ILIKE ? OR shipping_name ILIKE ?", term, term, term)
	}

	db.Model(&models.Order{}).Count(&total)
	db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&orders)

	totalPages := int((total + int64(limit) - 1) / int64(limit))
	if totalPages == 0 {
		totalPages = 1
	}

	// Badge & dropdown options
	statusOptions := map[string]string{
		"pending":    "Chờ xử lý",
		"confirmed":  "Đã xác nhận",
		"processing": "Đang xử lý",
		"shipped":    "Đã gửi",
		"delivered":  "Đã giao",
		"cancelled":  "Đã hủy",
	}

	statusBadges := map[string]gin.H{
		"pending":    {"label": "Chờ xử lý", "color": "bg-yellow-100 text-yellow-800"},
		"confirmed":  {"label": "Đã xác nhận", "color": "bg-blue-100 text-blue-800"},
		"processing": {"label": "Đang xử lý", "color": "bg-purple-100 text-purple-800"},
		"shipped":    {"label": "Đã gửi", "color": "bg-indigo-100 text-indigo-800"},
		"delivered":  {"label": "Đã giao", "color": "bg-green-100 text-green-800"},
		"cancelled":  {"label": "Đã hủy", "color": "bg-red-100 text-red-800"},
	}

	paymentBadges := map[string]gin.H{
		"pending":  {"label": "Chờ thanh toán", "color": "bg-yellow-100 text-yellow-800"},
		"paid":     {"label": "Đã thanh toán", "color": "bg-green-100 text-green-800"},
		"failed":   {"label": "Thất bại", "color": "bg-red-100 text-red-800"},
		"refunded": {"label": "Đã hoàn tiền", "color": "bg-gray-100 text-gray-800"},
	}

	u, _ := c.Get("user")

	// Tạo template + FuncMap giống hệt ProductsIndex/UsersIndex
	tmpl := template.New("orders").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
		"sequence": func(start, end int) []int {
			var s []int
			for i := start; i <= end; i++ {
				s = append(s, i)
			}
			return s
		},
	})

	tmpl, err := tmpl.ParseFiles(
		"templates/admin/base.html",
		"templates/admin/orders/index.html",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi tải template: " + err.Error()})
		return
	}

	c.Status(http.StatusOK)
	err = tmpl.ExecuteTemplate(c.Writer, "admin-base", gin.H{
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
			"status":         status,
			"search":         search,
			"payment_status": paymentStatus,
		},
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Lỗi render template: " + err.Error()})
	}
}

// OrderShow - Chi tiết đơn hàng
func (a *AdminController) OrderShow(c *gin.Context) {
	id := c.Param("id")

	var order models.Order
	err := config.DB.Preload("User").
		Preload("OrderItems").
		Preload("OrderItems.Product").
		Preload("OrderItems.Product.Images").
		First(&order, id).Error

	if err != nil {
		c.HTML(http.StatusNotFound, "errors/404.html", gin.H{
			"title": "Không tìm thấy đơn hàng",
		})
		return
	}

	u, _ := c.Get("user")

	tmpl := template.New("order_show").Funcs(template.FuncMap{
		"formatPrice": func(amount float64) string {
			return fmt.Sprintf("%.0f", amount)
		},
		"add":     func(a, b int) int { return a + b },
		"sub":     func(a, b int) int { return a - b },
		"mul":     func(a, b float64) float64 { return a * b },
		"float64": func(i int) float64 { return float64(i) },
	})

	tmpl, err = tmpl.ParseFiles(
		"templates/admin/base.html",
		"templates/admin/orders/show.html",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusOK)
	err = tmpl.ExecuteTemplate(c.Writer, "admin-base", gin.H{
		"title":       "Đơn hàng #" + order.OrderNumber,
		"currentPage": "orders",
		"order":       order,
		"user":        u,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}

// UpdateOrderStatus - Cập nhật trạng thái đơn hàng
func (a *AdminController) UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")
	newStatus := c.PostForm("status")
	adminNote := c.PostForm("admin_note")

	if newStatus == "" {
		c.Redirect(http.StatusFound, "/admin/orders/"+id)
		return
	}

	var order models.Order
	if err := config.DB.First(&order, id).Error; err != nil {
		c.Redirect(http.StatusFound, "/admin/orders")
		return
	}

	// Validate trạng thái hợp lệ - chỉ cho phép các status chuẩn
	validStatuses := map[string]bool{
		"pending":    true,
		"confirmed":  true,
		"processing": true,
		"shipping":   true,
		"completed":  true,
		"canceled":   true,
	}

	if !validStatuses[newStatus] {
		c.Redirect(http.StatusFound, "/admin/orders/"+id)
		return
	}

	// Cập nhật status
	oldStatus := order.Status
	order.Status = newStatus

	// Cập nhật timestamps dựa trên status
	now := time.Now()
	switch newStatus {
	case "confirmed":
		if order.PaidAt == nil {
			order.PaidAt = &now
			order.PaymentStatus = "paid"
		}
	case "processing":
		if order.PaidAt == nil {
			order.PaidAt = &now
			order.PaymentStatus = "paid"
		}
	case "shipping":
		order.ShippedAt = &now
	case "completed":
		order.DeliveredAt = &now
	case "canceled":
		order.CanceledAt = &now
	}

	// Cập nhật admin notes nếu có
	if adminNote != "" {
		if order.AdminNotes != "" {
			order.AdminNotes += "\n---\n" + adminNote
		} else {
			order.AdminNotes = adminNote
		}
	}

	if err := config.DB.Save(&order).Error; err != nil {
		c.Redirect(http.StatusFound, "/admin/orders/"+id)
		return
	}

	// Tạo order status history
	statusHistory := models.OrderStatusHistory{
		OrderID:    order.ID,
		Status:     newStatus,
		Comment:    fmt.Sprintf("Trạng thái thay đổi từ %s sang %s", oldStatus, newStatus),
		NotifyUser: true,
	}
	config.DB.Create(&statusHistory)

	// Redirect về trang show
	c.Redirect(http.StatusFound, "/admin/orders/"+id)
}

// InvoicesIndex - Danh sách hóa đơn
func (a *AdminController) InvoicesIndex(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	limit := 20
	offset := (page - 1) * limit

	status := c.Query("status")
	search := c.Query("search")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	var orders []models.Order
	var total int64

	db := config.DB.Preload("User")

	if status != "" {
		db = db.Where("status = ?", status)
	}
	if search != "" {
		term := "%" + search + "%"
		db = db.Where("order_number ILIKE ? OR shipping_first_name ILIKE ? OR shipping_last_name ILIKE ? OR shipping_phone ILIKE ?",
			term, term, term, term)
	}
	if startDate != "" {
		if parsedDate, err := time.Parse("2006-01-02", startDate); err == nil {
			db = db.Where("created_at >= ?", parsedDate)
		}
	}
	if endDate != "" {
		if parsedDate, err := time.Parse("2006-01-02", endDate); err == nil {
			db = db.Where("created_at <= ?", parsedDate.Add(24*time.Hour))
		}
	}

	db.Model(&models.Order{}).Count(&total)
	db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&orders)

	totalPages := int((total + int64(limit) - 1) / int64(limit))
	if totalPages == 0 {
		totalPages = 1
	}

	u, _ := c.Get("user")
	tmpl := template.New("invoices").Funcs(template.FuncMap{
		"add":     func(a, b int) int { return a + b },
		"sub":     func(a, b int) int { return a - b },
		"mul":     func(a, b float64) float64 { return a * b },
		"float64": func(i int) float64 { return float64(i) },
		"sequence": func(start, end int) []int {
			var s []int
			for i := start; i <= end; i++ {
				s = append(s, i)
			}
			return s
		},
		"max": func(a, b int) int {
			if a > b {
				return a
			}
			return b
		},
		"min": func(a, b int) int {
			if a < b {
				return a
			}
			return b
		},
	})

	tmpl, err := tmpl.ParseFiles(
		"templates/admin/base.html",
		"templates/admin/invoices/index.html",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error loading template: " + err.Error()})
		return
	}

	c.Status(http.StatusOK)
	err = tmpl.ExecuteTemplate(c.Writer, "admin-base", gin.H{
		"title":       "Quản lý hóa đơn",
		"currentPage": "invoices",
		"orders":      orders,
		"page":        page,
		"totalPages":  totalPages,
		"total":       total,
		"user":        u,
		"filters": gin.H{
			"search":     search,
			"status":     status,
			"start_date": startDate,
			"end_date":   endDate,
		},
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error rendering template: " + err.Error()})
	}
}

// AdminExportInvoice - Xuat hoa don PDF cho admin
func (a *AdminController) AdminExportInvoice(c *gin.Context) {
	id := c.Param("id")

	var order models.Order
	if err := config.DB.Preload("User").
		Preload("OrderItems.Product").
		Preload("OrderItems.Product.Images").
		Where("id = ?", id).
		First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	// Use InvoiceService to generate PDF
	invoiceService := services.NewInvoiceService()
	pdfBytes, err := invoiceService.GenerateInvoicePDF(order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tạo PDF"})
		return
	}

	// Set headers for PDF download
	filename := fmt.Sprintf("invoice_%s.pdf", order.OrderNumber)
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Length", strconv.Itoa(len(pdfBytes)))

	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}
