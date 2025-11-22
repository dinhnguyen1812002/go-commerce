package controllers

import (
	"net/http"
	"strconv"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type WishlistController struct{}

func (w *WishlistController) Index(c *gin.Context) {
	userID := c.GetUint("user_id")

	var wishlistItems []models.WishlistItem
	config.DB.Where("user_id = ?", userID).
		Preload("Product").
		Preload("Product.Images").
		Preload("Product.Category").
		Order("created_at DESC").
		Find(&wishlistItems)

	u, _ := c.Get("user")
	c.HTML(http.StatusOK, "wishlist/index", gin.H{
		"title":         "Danh sách yêu thích",
		"wishlistItems": wishlistItems,
		"user":          u,
	})
}

func (w *WishlistController) Add(c *gin.Context) {
	userID := c.GetUint("user_id")
	productIDStr := c.PostForm("product_id")

	productID, err := strconv.ParseUint(productIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID sản phẩm không hợp lệ"})
		return
	}

	// Check if product exists
	var product models.Product
	if err := config.DB.First(&product, productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sản phẩm không tồn tại"})
		return
	}

	// Check if already in wishlist
	var existing models.WishlistItem
	if err := config.DB.Where("user_id = ? AND product_id = ?", userID, productID).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Sản phẩm đã có trong danh sách yêu thích"})
		return
	}

	// Add to wishlist
	wishlistItem := models.WishlistItem{
		UserID:    userID,
		ProductID: uint(productID),
	}

	if err := config.DB.Create(&wishlistItem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể thêm vào danh sách yêu thích"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã thêm vào danh sách yêu thích"})
}

func (w *WishlistController) Remove(c *gin.Context) {
	userID := c.GetUint("user_id")
	productIDStr := c.Param("id")

	productID, err := strconv.ParseUint(productIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID sản phẩm không hợp lệ"})
		return
	}

	// Remove from wishlist
	result := config.DB.Where("user_id = ? AND product_id = ?", userID, productID).Delete(&models.WishlistItem{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể xóa khỏi danh sách yêu thích"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sản phẩm không có trong danh sách yêu thích"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã xóa khỏi danh sách yêu thích"})
}

func (w *WishlistController) Toggle(c *gin.Context) {
	userID := c.GetUint("user_id")
	productIDStr := c.PostForm("product_id")

	productID, err := strconv.ParseUint(productIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID sản phẩm không hợp lệ"})
		return
	}

	// Check if exists
	var existing models.WishlistItem
	if err := config.DB.Where("user_id = ? AND product_id = ?", userID, productID).First(&existing).Error; err == nil {
		// Remove if exists
		config.DB.Delete(&existing)
		c.JSON(http.StatusOK, gin.H{"message": "Đã xóa khỏi danh sách yêu thích", "action": "removed"})
		return
	}

	// Add if doesn't exist
	wishlistItem := models.WishlistItem{
		UserID:    userID,
		ProductID: uint(productID),
	}

	if err := config.DB.Create(&wishlistItem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể thêm vào danh sách yêu thích"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã thêm vào danh sách yêu thích", "action": "added"})
}
