package controllers

import (
	"net/http"
	"strconv"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type CartController struct{}

func (cart *CartController) Index(c *gin.Context) {
	userID := c.GetUint("userID")

	var cartItems []models.CartItem
	config.DB.Where("user_id = ?", userID).
		Preload("Product").
		Preload("Product.Images").
		Find(&cartItems)

	// Calculate total
	var total float64
	for _, item := range cartItems {
		total += item.Price * float64(item.Quantity)
	}

	u, _ := c.Get("user")
	c.HTML(http.StatusOK, "cart/index", gin.H{
		"title":     "Giỏ hàng",
		"cartItems": cartItems,
		"total":     total,
		"user":      u,
	})
}

func (cart *CartController) Add(c *gin.Context) {
	userID := c.GetUint("userID")
	productID, _ := strconv.ParseUint(c.PostForm("product_id"), 10, 32)
	quantity, _ := strconv.Atoi(c.DefaultPostForm("quantity", "1"))

	// Get product
	var product models.Product
	if err := config.DB.First(&product, productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sản phẩm không tồn tại"})
		return
	}

	// Check if item already exists in cart
	var existingItem models.CartItem
	result := config.DB.Where("user_id = ? AND product_id = ?", userID, productID).First(&existingItem)

	if result.Error == nil {
		// Update quantity
		existingItem.Quantity += quantity
		config.DB.Save(&existingItem)
	} else {
		// Create new cart item
		cartItem := models.CartItem{
			UserID:    userID,
			ProductID: uint(productID),
			Quantity:  quantity,
			Price:     product.Price,
		}
		config.DB.Create(&cartItem)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã thêm vào giỏ hàng"})
}

func (cart *CartController) Update(c *gin.Context) {
	userID := c.GetUint("userID")
	itemID := c.Param("id")
	quantity, _ := strconv.Atoi(c.PostForm("quantity"))

	var cartItem models.CartItem
	result := config.DB.Where("id = ? AND user_id = ?", itemID, userID).First(&cartItem)

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy sản phẩm trong giỏ hàng"})
		return
	}

	if quantity <= 0 {
		config.DB.Delete(&cartItem)
	} else {
		cartItem.Quantity = quantity
		config.DB.Save(&cartItem)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã cập nhật giỏ hàng"})
}

func (cart *CartController) Remove(c *gin.Context) {
	userID := c.GetUint("userID")
	itemID := c.Param("id")

	result := config.DB.Where("id = ? AND user_id = ?", itemID, userID).Delete(&models.CartItem{})

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy sản phẩm trong giỏ hàng"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã xóa khỏi giỏ hàng"})
}
