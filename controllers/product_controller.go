package controllers

import (
	"net/http"
	"strconv"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type ProductController struct{}

func (p *ProductController) Index(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := 12
	offset := (page - 1) * limit

	categoryID := c.Query("category")
	sortBy := c.DefaultQuery("sort", "created_at")
	minPrice := c.Query("min_price")
	maxPrice := c.Query("max_price")

	var products []models.Product
	var total int64

	db := config.DB.Where("is_active = ?", true).
		Preload("Images").
		Preload("Category")

	// Filter by category
	if categoryID != "" {
		db = db.Where("category_id = ?", categoryID)
	}

	// Filter by price range
	if minPrice != "" {
		db = db.Where("price >= ?", minPrice)
	}
	if maxPrice != "" {
		db = db.Where("price <= ?", maxPrice)
	}

	// Sort
	switch sortBy {
	case "price_asc":
		db = db.Order("price ASC")
	case "price_desc":
		db = db.Order("price DESC")
	case "name":
		db = db.Order("name ASC")
	case "popular":
		db = db.Order("sale_count DESC")
	default:
		db = db.Order("created_at DESC")
	}

	db.Model(&models.Product{}).Count(&total)
	db.Offset(offset).Limit(limit).Find(&products)

	// Get categories for filter
	var categories []models.Category
	config.DB.Where("is_active = ?", true).Find(&categories)

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	u, _ := c.Get("user")
	c.HTML(http.StatusOK, "products/index", gin.H{
		"title":      "Sản phẩm",
		"products":   products,
		"categories": categories,
		"page":       page,
		"totalPages": totalPages,
		"total":      total,
		"user":       u,
		"filters": gin.H{
			"category": categoryID,
			"sort":     sortBy,
			"minPrice": minPrice,
			"maxPrice": maxPrice,
		},
	})
}

func (p *ProductController) Show(c *gin.Context) {
	slug := c.Param("slug")

	var product models.Product
	// result := config.DB.Where("id = ? AND is_active = ? OR slug= ?", id, true).
	// 	Preload("Images").
	// 	Preload("Category").
	// 	First(&product)

	result := config.DB.Where("slug = ? AND is_active = ?", slug, true).
		Preload("Images").
		Preload("Category").
		First(&product)
 
	if result.Error != nil {
		c.HTML(http.StatusNotFound, "errors/404", gin.H{
			"title": "Không tìm thấy sản phẩm",
		})
		return
	}

	// Increment view count
	config.DB.Model(&product).Update("view_count", product.ViewCount+1)

	// Get related products
	var relatedProducts []models.Product
	config.DB.Where("category_id = ? AND id != ? AND is_active = ?",
		product.CategoryID, product.ID, true).
		Preload("Images").
		Limit(4).Find(&relatedProducts)

	u, _ := c.Get("user")
	c.HTML(http.StatusOK, "products/show", gin.H{
		"title":           product.Name,
		"product":         product,
		"relatedProducts": relatedProducts,
		"user":            u,
	})
}

func (p *ProductController) Category(c *gin.Context) {
	slug := c.Param("slug")

	var category models.Category
	result := config.DB.Where("slug = ? AND is_active = ?", slug, true).
		Preload("Products", "is_active = ?", true).
		Preload("Products.Images").
		First(&category)

	if result.Error != nil {
		c.HTML(http.StatusNotFound, "errors/404", gin.H{
			"title": "Không tìm thấy danh mục",
		})
		return
	}

	u, _ := c.Get("user")
	c.HTML(http.StatusOK, "categories/show", gin.H{
		"title":    category.Name,
		"category": category,
		"user":     u,
	})
}
