package controllers

import (
	"net/http"
	"strconv"
	"time"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type VoucherController struct{}

func (v *VoucherController) ValidateVoucher(c *gin.Context) {
	userID := c.GetUint("userID")

	var req struct {
		Code     string  `json:"code" binding:"required"`
		Subtotal float64 `json:"subtotal" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var voucher models.Voucher
	if err := config.DB.Where("code = ? AND is_active = ?", req.Code, true).First(&voucher).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mã giảm giá không tồn tại hoặc đã hết hạn"})
		return
	}

	// Check date validity
	now := time.Now()
	if now.Before(voucher.StartDate) || now.After(voucher.EndDate) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mã giảm giá không có hiệu lực"})
		return
	}

	// Check minimum amount requirement
	if voucher.MinAmount > 0 && req.Subtotal < voucher.MinAmount {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Đơn hàng tối thiểu phải từ " + strconv.FormatFloat(voucher.MinAmount, 'f', 0, 64) + " VNĐ",
		})
		return
	}

	// Check usage limit
	if voucher.UsageLimit > 0 && voucher.UsageCount >= voucher.UsageLimit {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mã giảm giá đã hết lượt sử dụng"})
		return
	}

	// Check user usage limit
	if voucher.UserLimit > 0 {
		var userUsageCount int64
		config.DB.Model(&models.OrderVoucher{}).
			Joins("JOIN orders ON order_vouchers.order_id = orders.id").
			Where("order_vouchers.voucher_id = ? AND orders.user_id = ?", voucher.ID, userID).
			Count(&userUsageCount)

		if int(userUsageCount) >= voucher.UserLimit {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Bạn đã sử dụng hết lượt mã giảm giá này"})
			return
		}
	}

	// Calculate discount
	var discount float64
	if voucher.Type == "percentage" {
		discount = req.Subtotal * (voucher.Value / 100)
		if voucher.MaxDiscount > 0 && discount > voucher.MaxDiscount {
			discount = voucher.MaxDiscount
		}
	} else {
		discount = voucher.Value
		if discount > req.Subtotal {
			discount = req.Subtotal
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"voucher":  voucher,
		"discount": discount,
		"message":  "Mã giảm giá hợp lệ",
	})
}

func (v *VoucherController) ApplyVoucher(c *gin.Context) {
	userID := c.GetUint("userID")

	var req struct {
		Code     string  `json:"code" binding:"required"`
		OrderID  uint    `json:"order_id" binding:"required"`
		Subtotal float64 `json:"subtotal" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Simulate validation response
	var voucher models.Voucher
	if err := config.DB.Where("code = ? AND is_active = ?", req.Code, true).First(&voucher).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mã giảm giá không tồn tại hoặc đã hết hạn"})
		return
	}

	// Check date validity
	now := time.Now()
	if now.Before(voucher.StartDate) || now.After(voucher.EndDate) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mã giảm giá không có hiệu lực"})
		return
	}

	// Check minimum amount requirement
	if voucher.MinAmount > 0 && req.Subtotal < voucher.MinAmount {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Đơn hàng tối thiểu phải từ " + strconv.FormatFloat(voucher.MinAmount, 'f', 0, 64) + " VNĐ",
		})
		return
	}

	// Check usage limit
	if voucher.UsageLimit > 0 && voucher.UsageCount >= voucher.UsageLimit {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mã giảm giá đã hết lượt sử dụng"})
		return
	}

	// Check user usage limit
	if voucher.UserLimit > 0 {
		var userUsageCount int64
		config.DB.Model(&models.OrderVoucher{}).
			Joins("JOIN orders ON order_vouchers.order_id = orders.id").
			Where("order_vouchers.voucher_id = ? AND orders.user_id = ?", voucher.ID, userID).
			Count(&userUsageCount)

		if int(userUsageCount) >= voucher.UserLimit {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Bạn đã sử dụng hết lượt mã giảm giá này"})
			return
		}
	}

	// Check if voucher already applied to this order
	var existingOrderVoucher models.OrderVoucher
	if err := config.DB.Where("order_id = ? AND voucher_id = ?", req.OrderID, voucher.ID).First(&existingOrderVoucher).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mã giảm giá đã được áp dụng cho đơn hàng này"})
		return
	}

	// Calculate discount
	var discount float64
	if voucher.Type == "percentage" {
		discount = req.Subtotal * (voucher.Value / 100)
		if voucher.MaxDiscount > 0 && discount > voucher.MaxDiscount {
			discount = voucher.MaxDiscount
		}
	} else {
		discount = voucher.Value
		if discount > req.Subtotal {
			discount = req.Subtotal
		}
	}

	// Create order voucher
	orderVoucher := models.OrderVoucher{
		OrderID:   req.OrderID,
		VoucherID: voucher.ID,
		Discount:  discount,
	}

	if err := config.DB.Create(&orderVoucher).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể áp dụng mã giảm giá"})
		return
	}

	// Update voucher usage count
	voucher.UsageCount++
	config.DB.Save(&voucher)

	// Update order discount amount
	var order models.Order
	config.DB.First(&order, req.OrderID)
	order.DiscountAmount += discount
	config.DB.Save(&order)

	c.JSON(http.StatusOK, gin.H{
		"message":       "Đã áp dụng mã giảm giá thành công",
		"discount":      discount,
		"order_voucher": orderVoucher,
	})
}

func (v *VoucherController) RemoveVoucher(c *gin.Context) {
	userID := c.GetUint("userID")

	orderID, err := strconv.ParseUint(c.Param("order_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	voucherID, err := strconv.ParseUint(c.Param("voucher_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID voucher không hợp lệ"})
		return
	}

	// Check if order belongs to user
	var order models.Order
	if err := config.DB.Where("id = ? AND user_id = ?", orderID, userID).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	var orderVoucher models.OrderVoucher
	if err := config.DB.Where("order_id = ? AND voucher_id = ?", orderID, voucherID).First(&orderVoucher).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy mã giảm giá trên đơn hàng"})
		return
	}

	// Remove voucher
	config.DB.Delete(&orderVoucher)

	// Update order discount amount
	order.DiscountAmount -= orderVoucher.Discount
	config.DB.Save(&order)

	// Decrease voucher usage count
	var voucher models.Voucher
	config.DB.First(&voucher, voucherID)
	if voucher.UsageCount > 0 {
		voucher.UsageCount--
		config.DB.Save(&voucher)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã xóa mã giảm giá thành công"})
}

func (v *VoucherController) GetOrderVouchers(c *gin.Context) {
	userID := c.GetUint("userID")

	orderID, err := strconv.ParseUint(c.Param("order_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	// Check if order belongs to user
	var order models.Order
	if err := config.DB.Where("id = ? AND user_id = ?", orderID, userID).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	var orderVouchers []models.OrderVoucher
	config.DB.Preload("Voucher").Where("order_id = ?", orderID).Find(&orderVouchers)

	c.JSON(http.StatusOK, gin.H{"vouchers": orderVouchers})
}

func (v *VoucherController) GetUserVouchers(c *gin.Context) {
	userID := c.GetUint("userID")

	// Get all active vouchers
	var vouchers []models.Voucher
	config.DB.Where("is_active = ? AND start_date <= ? AND end_date >= ?",
		true, time.Now(), time.Now()).Find(&vouchers)

	// Filter vouchers that user can use
	var availableVouchers []models.Voucher
	for _, voucher := range vouchers {
		canUse := true

		// Check usage limit
		if voucher.UsageLimit > 0 && voucher.UsageCount >= voucher.UsageLimit {
			canUse = false
		}

		// Check user usage limit
		if voucher.UserLimit > 0 && canUse {
			var userUsageCount int64
			config.DB.Model(&models.OrderVoucher{}).
				Joins("JOIN orders ON order_vouchers.order_id = orders.id").
				Where("order_vouchers.voucher_id = ? AND orders.user_id = ?", voucher.ID, userID).
				Count(&userUsageCount)

			if int(userUsageCount) >= voucher.UserLimit {
				canUse = false
			}
		}

		if canUse {
			availableVouchers = append(availableVouchers, voucher)
		}
	}

	c.JSON(http.StatusOK, gin.H{"vouchers": availableVouchers})
}

// Admin functions
func (v *VoucherController) Index(c *gin.Context) {
	var vouchers []models.Voucher
	config.DB.Order("created_at DESC").Find(&vouchers)

	c.HTML(http.StatusOK, "admin/vouchers/index", gin.H{
		"title":    "Quản lý mã giảm giá",
		"vouchers": vouchers,
	})
}

func (v *VoucherController) Create(c *gin.Context) {
	var req struct {
		Code        string  `json:"code" binding:"required"`
		Name        string  `json:"name" binding:"required"`
		Description string  `json:"description"`
		Type        string  `json:"type" binding:"required,oneof=percentage fixed"`
		Value       float64 `json:"value" binding:"required"`
		MinAmount   float64 `json:"min_amount"`
		MaxDiscount float64 `json:"max_discount"`
		UsageLimit  int     `json:"usage_limit"`
		UserLimit   int     `json:"user_limit"`
		StartDate   string  `json:"start_date" binding:"required"`
		EndDate     string  `json:"end_date" binding:"required"`
		IsActive    bool    `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ngày bắt đầu không hợp lệ"})
		return
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ngày kết thúc không hợp lệ"})
		return
	}

	// Check if voucher code already exists
	var existingVoucher models.Voucher
	if err := config.DB.Where("code = ?", req.Code).First(&existingVoucher).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mã giảm giá đã tồn tại"})
		return
	}

	voucher := models.Voucher{
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Value:       req.Value,
		MinAmount:   req.MinAmount,
		MaxDiscount: req.MaxDiscount,
		UsageLimit:  req.UsageLimit,
		UserLimit:   req.UserLimit,
		StartDate:   startDate,
		EndDate:     endDate,
		IsActive:    req.IsActive,
	}

	if err := config.DB.Create(&voucher).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tạo mã giảm giá"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Đã tạo mã giảm giá thành công",
		"voucher": voucher,
	})
}

func (v *VoucherController) Update(c *gin.Context) {
	voucherID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID không hợp lệ"})
		return
	}

	var voucher models.Voucher
	if err := config.DB.First(&voucher, voucherID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy mã giảm giá"})
		return
	}

	var req struct {
		Name        string  `json:"name" binding:"required"`
		Description string  `json:"description"`
		Type        string  `json:"type" binding:"required,oneof=percentage fixed"`
		Value       float64 `json:"value" binding:"required"`
		MinAmount   float64 `json:"min_amount"`
		MaxDiscount float64 `json:"max_discount"`
		UsageLimit  int     `json:"usage_limit"`
		UserLimit   int     `json:"user_limit"`
		StartDate   string  `json:"start_date" binding:"required"`
		EndDate     string  `json:"end_date" binding:"required"`
		IsActive    bool    `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ngày bắt đầu không hợp lệ"})
		return
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Ngày kết thúc không hợp lệ"})
		return
	}

	voucher.Name = req.Name
	voucher.Description = req.Description
	voucher.Type = req.Type
	voucher.Value = req.Value
	voucher.MinAmount = req.MinAmount
	voucher.MaxDiscount = req.MaxDiscount
	voucher.UsageLimit = req.UsageLimit
	voucher.UserLimit = req.UserLimit
	voucher.StartDate = startDate
	voucher.EndDate = endDate
	voucher.IsActive = req.IsActive

	if err := config.DB.Save(&voucher).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật mã giảm giá"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Đã cập nhật mã giảm giá thành công",
		"voucher": voucher,
	})
}

func (v *VoucherController) Delete(c *gin.Context) {
	voucherID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID không hợp lệ"})
		return
	}

	var voucher models.Voucher
	if err := config.DB.First(&voucher, voucherID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy mã giảm giá"})
		return
	}

	if err := config.DB.Delete(&voucher).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể xóa mã giảm giá"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã xóa mã giảm giá thành công"})
}
