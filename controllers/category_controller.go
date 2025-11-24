package controllers

import (
	"ecommerce/config"
	"ecommerce/models"
	"fmt"
	"html/template"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type CategoryController struct{}

// Index handles GET /admin/categories
func (cc *CategoryController) Index(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := 20
	offset := (page - 1) * limit

	search := c.Query("search")
	status := c.Query("status")

	var categories []models.Category
	var total int64

	db := config.DB

	if search != "" {
		db = db.Where("name ILIKE ?", "%"+search+"%")
	}

	if status == "active" {
		db = db.Where("is_active = ?", true)
	} else if status == "inactive" {
		db = db.Where("is_active = ?", false)
	}

	// Count total records
	db.Model(&models.Category{}).Count(&total)

	// Get paginated categories
	db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&categories)

	totalPages := int((total + int64(limit) - 1) / int64(limit))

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
		"filters": gin.H{
			"search": search,
			"status": status,
		},
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error rendering template: " + err.Error()})
	}
}

// New handles GET /admin/categories/new
func (cc *CategoryController) New(c *gin.Context) {
	var categories []models.Category
	config.DB.Where("parent_id IS NULL").Find(&categories)

	u, _ := c.Get("user")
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
		"user":       u,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error rendering template: " + err.Error()})
	}
}

// Edit handles GET /admin/categories/:id/edit
func (cc *CategoryController) Edit(c *gin.Context) {
	id := c.Param("id")
	var category models.Category

	if err := config.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Danh mục không tồn tại"})
		return
	}

	var categories []models.Category
	config.DB.Where("id != ? AND (parent_id IS NULL OR parent_id = 0)", id).Find(&categories)

	u, _ := c.Get("user")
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
		"user":       u,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error rendering template: " + err.Error()})
	}
}

// Create handles POST /admin/categories
func (cc *CategoryController) Create(c *gin.Context) {
	var input struct {
		Name            string `form:"name" binding:"required"`
		Slug            string `form:"slug"`
		ParentID        uint   `form:"parent_id"`
		Description     string `form:"description"`
		IsActive        bool   `form:"is_active"`
		
	}

	if err := c.ShouldBind(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate slug from name if not provided
	slug := input.Slug
	if slug == "" {
		slug = strings.ToLower(strings.ReplaceAll(input.Name, " ", "-"))
		slug = regexp.MustCompile(`[^a-zA-Z0-9-]`).ReplaceAllString(slug, "")
	}

	// Check if slug is unique
	var existingCategory models.Category
	if err := config.DB.Where("slug = ?", slug).First(&existingCategory).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Slug đã tồn tại"})
		return
	}

	// Handle file upload
	file, err := c.FormFile("image")
	var imagePath string

	if err == nil {
		// Save the uploaded file
		dst := "static/uploads/categories/" + file.Filename
		if err := c.SaveUploadedFile(file, dst); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lưu hình ảnh"})
			return
		}
		imagePath = "/" + dst
	}

	// Create category
	category := models.Category{
		Name:        input.Name,
		Slug:        slug,
		Description: input.Description,
		Image:       imagePath,
		IsActive:    input.IsActive,
	}

	if input.ParentID > 0 {
		category.ParentID = &input.ParentID
	}

	if err := config.DB.Create(&category).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tạo danh mục"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"message":  "Danh mục đã được tạo thành công",
		"redirect": "/admin/categories",
	})
}

// Update handles PUT /admin/categories/:id
func (cc *CategoryController) Update(c *gin.Context) {
	id := c.Param("id")
	var category models.Category

	if err := config.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Danh mục không tồn tại"})
		return
	}

	var input struct {
		Name            string `form:"name" binding:"required"`
		Slug            string `form:"slug"`
		ParentID        uint   `form:"parent_id"`
		Description     string `form:"description"`
		IsActive        bool   `form:"is_active"`
		      
	}

	if err := c.ShouldBind(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate slug from name if not provided
	slug := input.Slug
	if slug == "" {
		slug = strings.ToLower(strings.ReplaceAll(input.Name, " ", "-"))
		slug = regexp.MustCompile(`[^a-zA-Z0-9-]`).ReplaceAllString(slug, "")
	}

	// Check if slug is unique (excluding current category)
	if slug != category.Slug {
		var existingCategory models.Category
		if err := config.DB.Where("slug = ? AND id != ?", slug, id).First(&existingCategory).Error; err == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Slug đã tồn tại"})
			return
		}
	}

	// Handle file upload
	file, err := c.FormFile("image")
	if err == nil {
		// Save the uploaded file
		dst := "static/uploads/categories/" + file.Filename
		if err := c.SaveUploadedFile(file, dst); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lưu hình ảnh"})
			return
		}
		category.Image = "/" + dst
	}

	// Update category
	category.Name = input.Name
	category.Slug = slug
	category.Description = input.Description
	category.IsActive = input.IsActive

	if input.ParentID > 0 {
		category.ParentID = &input.ParentID
	} else {
		category.ParentID = nil
	}

	if err := config.DB.Save(&category).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật danh mục"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"message":  "Danh mục đã được cập nhật thành công",
		"redirect": "/admin/categories",
	})
}

// Delete handles DELETE /admin/categories/:id
func (cc *CategoryController) Delete(c *gin.Context) {
	id := c.Param("id")

	// Check if category exists
	var category models.Category
	if err := config.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Danh mục không tồn tại"})
		return
	}

	// Check if category has products
	var productCount int64
	config.DB.Model(&models.Product{}).Where("category_id = ?", id).Count(&productCount)
	if productCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Không thể xóa danh mục có sản phẩm"})
		return
	}

	// Check if category has subcategories
	var subcategoryCount int64
	config.DB.Model(&models.Category{}).Where("parent_id = ?", id).Count(&subcategoryCount)
	if subcategoryCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Không thể xóa danh mục có danh mục con"})
		return
	}

	// Delete category
	if err := config.DB.Delete(&category).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể xóa danh mục"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Danh mục đã được xóa thành công",
	})
}

// BulkUpdate handles POST /admin/categories/bulk-update
func (cc *CategoryController) BulkUpdate(c *gin.Context) {
	action := c.PostForm("action")
	ids := c.PostFormArray("ids[]")

	if len(ids) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Không có danh mục nào được chọn"})
		return
	}

	switch action {
	case "activate":
		config.DB.Model(&models.Category{}).Where("id IN ?", ids).Update("is_active", true)
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Đã kích hoạt các danh mục đã chọn"})
	case "deactivate":
		config.DB.Model(&models.Category{}).Where("id IN ?", ids).Update("is_active", false)
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Đã vô hiệu hóa các danh mục đã chọn"})
	case "delete":
		// Check if any categories have products or subcategories
		var productCount int64
		config.DB.Model(&models.Product{}).Where("category_id IN ?", ids).Count(&productCount)

		var subcategoryCount int64
		config.DB.Model(&models.Category{}).Where("parent_id IN ?", ids).Count(&subcategoryCount)

		if productCount > 0 || subcategoryCount > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Không thể xóa danh mục có sản phẩm hoặc danh mục con"})
		} else {
			config.DB.Where("id IN ?", ids).Delete(&models.Category{})
			c.JSON(http.StatusOK, gin.H{"success": true, "message": "Đã xóa các danh mục đã chọn"})
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Hành động không hợp lệ"})
	}
}

// Export handles GET /admin/categories/export
func (cc *CategoryController) Export(c *gin.Context) {
	format := c.Query("format")
	if format == "" {
		format = "csv"
	}

	var categories []models.Category
	db := config.DB

	// Apply filters
	search := c.Query("search")
	status := c.Query("status")

	if search != "" {
		db = db.Where("name ILIKE ?", "%"+search+"%")
	}
	if status == "active" {
		db = db.Where("is_active = ?", true)
	} else if status == "inactive" {
		db = db.Where("is_active = ?", false)
	}

	db.Find(&categories)

	if format == "csv" {
		c.Header("Content-Type", "text/csv")
		c.Header("Content-Disposition", "attachment; filename=categories.csv")

		// Write CSV header
		c.Writer.WriteString("ID,Name,Slug,Description,Status,Created At\n")

		// Write data
		for _, category := range categories {
			status := "Inactive"
			if category.IsActive {
				status = "Active"
			}
			c.Writer.WriteString(fmt.Sprintf("%d,%s,%s,%s,%s,%s\n",
				category.ID,
				category.Name,
				category.Slug,
				category.Description,
				status,
				category.CreatedAt.Format("2006-01-02 15:04:05")))
		}
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Định dạng không được hỗ trợ"})
	}
}
