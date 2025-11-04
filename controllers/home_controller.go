package controllers

import (
	"net/http"
	"strconv"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type HomeController struct{}

func (h *HomeController) Index(c *gin.Context) {
	// Get featured products
	var featuredProducts []models.Product
	config.DB.Where("is_featured = ? AND is_active = ?", true, true).
		Preload("Images").
		Preload("Category").
		Limit(8).Find(&featuredProducts)

	// Get new products
	var newProducts []models.Product
	config.DB.Where("is_active = ?", true).
		Preload("Images").
		Preload("Category").
		Order("created_at DESC").
		Limit(8).Find(&newProducts)

	// Get bestsellers
	var bestSellers []models.Product
	config.DB.Where("is_active = ?", true).
		Preload("Images").
		Preload("Category").
		Order("sale_count DESC").
		Limit(8).Find(&bestSellers)

	// Get categories
	var categories []models.Category
	config.DB.Where("is_active = ? AND parent_id IS NULL", true).
		Preload("Children").
		Find(&categories)

	c.HTML(http.StatusOK, "home/index.html", gin.H{
		"title":            "Trang chủ",
		"featuredProducts": featuredProducts,
		"newProducts":      newProducts,
		"bestSellers":      bestSellers,
		"categories":       categories,
	})
}

func (h *HomeController) Search(c *gin.Context) {
	query := c.Query("q")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := 12
	offset := (page - 1) * limit

	var products []models.Product
	var total int64

	db := config.DB.Where("is_active = ?", true).
		Preload("Images").
		Preload("Category")

	if query != "" {
		db = db.Where("name ILIKE ? OR description ILIKE ?", "%"+query+"%", "%"+query+"%")
	}

	db.Model(&models.Product{}).Count(&total)
	db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&products)

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	c.HTML(http.StatusOK, "search/results.html", gin.H{
		"title":      "Kết quả tìm kiếm",
		"products":   products,
		"query":      query,
		"page":       page,
		"totalPages": totalPages,
		"total":      total,
	})
}

//func (h *HomeController) Search(c *gin.Context) {
//	query := c.Query("q")
//	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
//	limit := 12
//	offset := (page - 1) * limit
//
//	var products []models.Product
//	var total int64
//
//	db := config.DB.Where("is_active = ?", true).
//		Preload("Images").
//		Preload("Category")
//
//	if query != "" {
//		db = db.Where("name ILIKE ? OR description ILIKE ?", "%"+query+"%", "%"+query+"%")
//	}
//
//	db.Model(&models.Product{}).Count(&total)
//	db.Offset(offset).Limit(limit).Find(&products)
//
//	totalPages := int((total + int64(limit) - 1) / int64(limit))
//
//	c.HTML(http.StatusOK, "products/search.html", gin.H{
//		"title":      "Tìm kiếm: " + query,
//		"products":   products,
//		"query":      query,
//		"page":       page,
//		"totalPages": totalPages,
//		"total":      total,
//	})
//}
