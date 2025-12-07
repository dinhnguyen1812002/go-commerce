package controllers

import (
	"net/http"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type CheckoutController struct{}

type paymentOption struct {
	Code        string
	Name        string
	Description string
}

func (cc *CheckoutController) Index(c *gin.Context) {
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

	var validItems []models.CartItem
	var subtotal float64
	for _, item := range cartItems {
		if item.Product.ID == 0 || !item.Product.IsActive || item.Product.Stock == 0 {
			config.DB.Delete(&item)
			continue
		}

		if item.Quantity > item.Product.Stock {
			item.Quantity = item.Product.Stock
			config.DB.Save(&item)
		}

		subtotal += item.Price * float64(item.Quantity)
		validItems = append(validItems, item)
	}

	var addresses []models.Address
	var defaultAddress *models.Address
	if hasUser {
		config.DB.Where("user_id = ?", userID).Order("is_default DESC, created_at DESC").Find(&addresses)
		for i := range addresses {
			if addresses[i].IsDefault {
				defaultAddress = &addresses[i]
				break
			}
		}
		if defaultAddress == nil && len(addresses) > 0 {
			defaultAddress = &addresses[0]
		}
	}

	var shippingMethods []models.ShippingMethod
	config.DB.Where("is_active = ?", true).Order("base_fee ASC").Find(&shippingMethods)

	paymentMethods := []paymentOption{
		{Code: "cod", Name: "Thanh toán khi nhận hàng (COD)", Description: "Thu hộ khi giao hàng"},
		{Code: "vnpay", Name: "VNPay", Description: "Thanh toán qua cổng VNPay"},
		{Code: "momo", Name: "MoMo", Description: "Ví điện tử MoMo"},
		{Code: "bank", Name: "Chuyển khoản ngân hàng", Description: "Thanh toán bằng chuyển khoản"},
	}

	var availableVouchers []models.Voucher
	config.DB.Where("is_active = ?", true).Order("end_date ASC").Limit(5).Find(&availableVouchers)

	tax := subtotal * 0.1
	shippingFee := 0.0
	discount := 0.0
	total := subtotal + tax + shippingFee - discount

	if subtotal == 0 {
		tax = 0
		total = 0
	}

	summary := gin.H{
		"Subtotal": subtotal,
		"Tax":      tax,
		"Shipping": shippingFee,
		"Discount": discount,
		"Total":    total,
	}

	u, _ := c.Get("user")

	c.HTML(http.StatusOK, "checkout/index", gin.H{
		"title":             "Thanh toán",
		"cartItems":         validItems,
		"addresses":         addresses,
		"defaultAddress":    defaultAddress,
		"shippingMethods":   shippingMethods,
		"paymentMethods":    paymentMethods,
		"availableVouchers": availableVouchers,
		"summary":           summary,
		"user":              u,
	})
}

func (cc *CheckoutController) Success(c *gin.Context) {
	userID := c.GetUint("userID")
	orderID := c.Query("order_id")

	if orderID == "" {
		c.Redirect(http.StatusFound, "/orders")
		return
	}

	var order models.Order
	if err := config.DB.Preload("OrderItems.Product.Images").
		Preload("User").
		Where("id = ? AND user_id = ?", orderID, userID).
		First(&order).Error; err != nil {
		c.Redirect(http.StatusFound, "/orders")
		return
	}

	u, _ := c.Get("user")

	c.HTML(http.StatusOK, "orders/success", gin.H{
		"title": "Đặt hàng thành công",
		"order": order,
		"user":  u,
	})
}
