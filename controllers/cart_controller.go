package controllers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type CartController struct{}

func (cart *CartController) Index(c *gin.Context) {
	userID, hasUser := c.Get("userID")
	sessionID := getSessionID(c)

	var cartItems []models.CartItem
	query := config.DB.Preload("Product").Preload("Product.Images")

	if hasUser {
		query = query.Where("user_id = ?", userID)
	} else {
		query = query.Where("session_id = ?", sessionID)
	}

	query.Find(&cartItems)

	// Filter out inactive products and check stock
	var validItems []models.CartItem
	for _, item := range cartItems {
		if item.Product.IsActive && item.Product.Stock > 0 {
			// Adjust quantity if stock is insufficient
			if item.Quantity > item.Product.Stock {
				item.Quantity = item.Product.Stock
				config.DB.Save(&item)
			}
			validItems = append(validItems, item)
		} else {
			// Remove out of stock or inactive items
			config.DB.Delete(&item)
		}
	}

	// Calculate totals
	var subtotal, total float64
	for _, item := range validItems {
		subtotal += item.Price * float64(item.Quantity)
	}
	total = subtotal // Will be updated later with tax and shipping

	u, _ := c.Get("user")
	c.HTML(http.StatusOK, "cart/index", gin.H{
		"title":     "Giỏ hàng",
		"cartItems": validItems,
		"subtotal":  subtotal,
		"total":     total,
		"user":      u,
	})
}

func (cart *CartController) Add(c *gin.Context) {
	userID, hasUser := c.Get("userID")
	sessionID := getSessionID(c)

	productID, err := strconv.ParseUint(c.PostForm("product_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID sản phẩm không hợp lệ"})
		return
	}

	quantity, _ := strconv.Atoi(c.DefaultPostForm("quantity", "1"))
	if quantity <= 0 {
		quantity = 1
	}

	variantID, _ := strconv.ParseUint(c.PostForm("variant_id"), 10, 32)

	// Get product
	var product models.Product
	if err := config.DB.First(&product, productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sản phẩm không tồn tại"})
		return
	}

	// Check if product is active and has sufficient stock
	if !product.IsActive {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Sản phẩm không khả dụng"})
		return
	}

	if product.Stock < quantity {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Số lượng sản phẩm không đủ"})
		return
	}

	// Check if item already exists in cart
	var existingItem models.CartItem
	query := config.DB.Where("product_id = ?", productID)
	if hasUser {
		query = query.Where("user_id = ?", userID)
	} else {
		query = query.Where("session_id = ?", sessionID)
	}

	if variantID > 0 {
		query = query.Where("variant_id = ?", variantID)
	}

	result := query.First(&existingItem)

	if result.Error == nil {
		// Update quantity
		newQuantity := existingItem.Quantity + quantity
		if product.Stock < newQuantity {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Số lượng sản phẩm không đủ"})
			return
		}
		existingItem.Quantity = newQuantity
		config.DB.Save(&existingItem)
	} else {
		// Create new cart item
		cartItem := models.CartItem{
			ProductID: uint(productID),
			VariantID: uint(variantID),
			Quantity:  quantity,
			Price:     product.Price,
		}

		if hasUser {
			cartItem.UserID = userID.(uint)
		} else {
			cartItem.SessionID = sessionID
		}

		config.DB.Create(&cartItem)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã thêm vào giỏ hàng"})
}

func (cart *CartController) Update(c *gin.Context) {
	userID, hasUser := c.Get("userID")
	sessionID := getSessionID(c)

	itemID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID không hợp lệ"})
		return
	}

	quantity, err := strconv.Atoi(c.PostForm("quantity"))
	if err != nil || quantity < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Số lượng không hợp lệ"})
		return
	}

	var cartItem models.CartItem
	query := config.DB.Where("id = ?", itemID)
	if hasUser {
		query = query.Where("user_id = ?", userID)
	} else {
		query = query.Where("session_id = ?", sessionID)
	}

	result := query.First(&cartItem)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy sản phẩm trong giỏ hàng"})
		return
	}

	// Load product to check stock
	config.DB.Preload("Product").First(&cartItem)

	if quantity == 0 {
		config.DB.Delete(&cartItem)
		c.JSON(http.StatusOK, gin.H{"message": "Đã xóa khỏi giỏ hàng"})
		return
	}

	if quantity > cartItem.Product.Stock {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Số lượng sản phẩm không đủ"})
		return
	}

	cartItem.Quantity = quantity
	config.DB.Save(&cartItem)

	c.JSON(http.StatusOK, gin.H{"message": "Đã cập nhật giỏ hàng"})
}

func (cart *CartController) Remove(c *gin.Context) {
	userID, hasUser := c.Get("userID")
	sessionID := getSessionID(c)

	itemID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID không hợp lệ"})
		return
	}

	query := config.DB.Where("id = ?", itemID)
	if hasUser {
		query = query.Where("user_id = ?", userID)
	} else {
		query = query.Where("session_id = ?", sessionID)
	}

	result := query.Delete(&models.CartItem{})
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy sản phẩm trong giỏ hàng"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã xóa khỏi giỏ hàng"})
}

func (cart *CartController) Clear(c *gin.Context) {
	userID, hasUser := c.Get("userID")
	sessionID := getSessionID(c)

	query := config.DB
	if hasUser {
		query = query.Where("user_id = ?", userID)
	} else {
		query = query.Where("session_id = ?", sessionID)
	}

	result := query.Delete(&models.CartItem{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể xóa giỏ hàng"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã xóa giỏ hàng"})
}

func (cart *CartController) GetCartCount(c *gin.Context) {
	userID, hasUser := c.Get("userID")
	sessionID := getSessionID(c)

	var count int64
	query := config.DB.Model(&models.CartItem{})
	if hasUser {
		query = query.Where("user_id = ?", userID)
	} else {
		query = query.Where("session_id = ?", sessionID)
	}
	query.Count(&count)

	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (cart *CartController) MergeCart(c *gin.Context) {
	userID := c.GetUint("userID")
	sessionID := getSessionID(c)

	// Get guest cart items
	var guestCartItems []models.CartItem
	config.DB.Where("session_id = ?", sessionID).Find(&guestCartItems)

	if len(guestCartItems) == 0 {
		c.JSON(http.StatusOK, gin.H{"message": "Giỏ hàng trống"})
		return
	}

	// Merge with user cart
	for _, guestItem := range guestCartItems {
		var existingItem models.CartItem
		result := config.DB.Where("user_id = ? AND product_id = ? AND variant_id = ?",
			userID, guestItem.ProductID, guestItem.VariantID).First(&existingItem)

		if result.Error == nil {
			// Update quantity
			existingItem.Quantity += guestItem.Quantity
			config.DB.Save(&existingItem)
		} else {
			// Transfer to user cart
			guestItem.UserID = userID
			guestItem.SessionID = ""
			config.DB.Save(&guestItem)
		}
	}

	// Clear guest cart
	config.DB.Where("session_id = ?", sessionID).Delete(&models.CartItem{})

	c.JSON(http.StatusOK, gin.H{"message": "Đã gộp giỏ hàng"})
}

// Helper function to get session ID
func getSessionID(c *gin.Context) string {
	sessionID, _ := c.Cookie("cart_session")
	if sessionID == "" {
		sessionID = fmt.Sprintf("guest_%d", time.Now().Unix())
		c.SetCookie("cart_session", sessionID, 86400*30, "/", "", false, true)
	}
	return sessionID
}
