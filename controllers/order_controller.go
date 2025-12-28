package controllers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"ecommerce/config"
	"ecommerce/models"
	"ecommerce/services"

	"github.com/gin-gonic/gin"
)

type OrderController struct{}

func (o *OrderController) CreateOrder(c *gin.Context) {
	userID := c.GetUint("userID")
	sessionID := getSessionID(c)

	var req struct {
		ShippingAddressID uint   `json:"shipping_address_id"`
		BillingAddressID  uint   `json:"billing_address_id"`
		ShippingMethod    string `json:"shipping_method"`
		PaymentMethod     string `json:"payment_method" binding:"required"`
		VoucherCode       string `json:"voucher_code"`
		CustomerNotes     string `json:"customer_notes"`
		Items             []struct {
			ProductID uint `json:"product_id" binding:"required"`
			VariantID uint `json:"variant_id"`
			Quantity  int  `json:"quantity" binding:"required"`
		} `json:"items"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// If no items provided, get from cart
	if len(req.Items) == 0 {
		var cartItems []models.CartItem
		query := config.DB.Preload("Product")
		if userID != 0 {
			query = query.Where("user_id = ?", userID)
		} else {
			query = query.Where("session_id = ?", sessionID)
		}
		query.Find(&cartItems)

		if len(cartItems) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Giỏ hàng trống"})
			return
		}

		for _, item := range cartItems {
			req.Items = append(req.Items, struct {
				ProductID uint `json:"product_id" binding:"required"`
				VariantID uint `json:"variant_id"`
				Quantity  int  `json:"quantity" binding:"required"`
			}{
				ProductID: item.ProductID,
				VariantID: item.VariantID,
				Quantity:  item.Quantity,
			})
		}
	}

	// Validate stock and calculate totals
	var subtotal float64
	var orderItems []models.OrderItem
	var stockLockItems []struct {
		ProductID uint
		Quantity  int
	}

	for _, item := range req.Items {
		var product models.Product
		if err := config.DB.First(&product, item.ProductID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Sản phẩm không tồn tại"})
			return
		}

		if !product.IsActive {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Sản phẩm " + product.Name + " không khả dụng"})
			return
		}

		if product.Stock < item.Quantity {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Sản phẩm " + product.Name + " không đủ tồn kho"})
			return
		}

		subtotal += product.Price * float64(item.Quantity)

		orderItems = append(orderItems, models.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     product.Price,
		})

		stockLockItems = append(stockLockItems, struct {
			ProductID uint
			Quantity  int
		}{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		})
	}

	// Calculate shipping fee
	var shippingFee float64
	var shippingMethodID *uint
	if req.ShippingMethod != "" {
		var shippingMethod models.ShippingMethod
		if err := config.DB.Where("code = ? AND is_active = ?", req.ShippingMethod, true).First(&shippingMethod).Error; err == nil {
			shippingMethodID = &shippingMethod.ID
			shippingFee = shippingMethod.BaseFee
			if shippingMethod.FreeThreshold > 0 && subtotal >= shippingMethod.FreeThreshold {
				shippingFee = 0
			}
		}
	}

	// Calculate tax (10% VAT)
	taxAmount := subtotal * 0.1

	// Apply voucher if provided
	var discountAmount float64
	if req.VoucherCode != "" {
		var voucher models.Voucher
		if err := config.DB.Where("code = ? AND is_active = ?", req.VoucherCode, true).First(&voucher).Error; err == nil {
			now := time.Now()
			if now.After(voucher.StartDate) && now.Before(voucher.EndDate) {
				if voucher.MinAmount == 0 || subtotal >= voucher.MinAmount {
					if voucher.Type == "percentage" {
						discountAmount = subtotal * (voucher.Value / 100)
						if voucher.MaxDiscount > 0 && discountAmount > voucher.MaxDiscount {
							discountAmount = voucher.MaxDiscount
						}
					} else {
						discountAmount = voucher.Value
						if discountAmount > subtotal {
							discountAmount = subtotal
						}
					}
				}
			}
		}
	}

	// Calculate total
	totalAmount := subtotal + taxAmount + shippingFee - discountAmount

	// Generate order number
	orderNumber := fmt.Sprintf("ORD%d%02d%02d%04d",
		time.Now().Year(), time.Now().Month(), time.Now().Day(),
		time.Now().Unix()%10000)

	// Create order
	order := models.Order{
		UserID:           userID,
		OrderNumber:      orderNumber,
		Status:           "pending",
		PaymentStatus:    "pending",
		Subtotal:         subtotal,
		TaxAmount:        taxAmount,
		ShippingFee:      shippingFee,
		ShippingMethodID: shippingMethodID,
		DiscountAmount:   discountAmount,
		TotalAmount:      totalAmount,
		PaymentMethod:    req.PaymentMethod,
		CustomerNotes:    req.CustomerNotes,
	}

	// Set shipping address
	if req.ShippingAddressID > 0 {
		var address models.Address
		if err := config.DB.Where("id = ? AND user_id = ?", req.ShippingAddressID, userID).First(&address).Error; err == nil {
			order.ShippingFirstName = address.FirstName
			order.ShippingLastName = address.LastName
			order.ShippingPhone = address.Phone
			order.ShippingAddress = address.Address
			order.ShippingCity = address.City
			order.ShippingDistrict = address.District
			order.ShippingWard = address.Ward
			order.ShippingPostalCode = address.PostalCode
			order.ShippingCountry = address.Country
		}
	}

	if err := config.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tạo đơn hàng"})
		return
	}

	// Create order items
	for i, item := range orderItems {
		item.OrderID = order.ID
		orderItems[i] = item
	}

	if err := config.DB.CreateInBatches(orderItems, 100).Error; err != nil {
		config.DB.Delete(&order) // Rollback order creation
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tạo chi tiết đơn hàng"})
		return
	}

	// Apply voucher to order
	if req.VoucherCode != "" && discountAmount > 0 {
		var voucher models.Voucher
		config.DB.Where("code = ?", req.VoucherCode).First(&voucher)

		orderVoucher := models.OrderVoucher{
			OrderID:   order.ID,
			VoucherID: voucher.ID,
			Discount:  discountAmount,
		}
		config.DB.Create(&orderVoucher)

		// Update voucher usage count
		voucher.UsageCount++
		config.DB.Save(&voucher)
	}

	// Lock stock
	// inv := InventoryController{}
	// Simulate stock lock (in real implementation, call inv.LockStock)
	for _, item := range stockLockItems {
		stockLock := models.StockLock{
			OrderID:   order.ID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			ExpiresAt: time.Now().Add(30 * time.Minute),
			IsActive:  true,
		}
		config.DB.Create(&stockLock)
	}

	// Clear cart if user is logged in
	if userID != 0 {
		config.DB.Where("user_id = ?", userID).Delete(&models.CartItem{})
	} else {
		config.DB.Where("session_id = ?", sessionID).Delete(&models.CartItem{})
	}

	// Create initial order status history
	statusHistory := models.OrderStatusHistory{
		OrderID:    order.ID,
		Status:     "pending",
		Comment:    "Đơn hàng đã được tạo",
		NotifyUser: true,
	}
	config.DB.Create(&statusHistory)

	// Check if request is JSON or form
	contentType := c.GetHeader("Content-Type")
	if contentType == "application/json" {
		c.JSON(http.StatusCreated, gin.H{
			"message":  "Đơn hàng đã được tạo thành công",
			"order":    order,
			"order_id": order.ID,
		})
	} else {
		// Redirect to success page for form submission
		c.Redirect(http.StatusFound, "/checkout/success?order_id="+fmt.Sprint(order.ID))
	}
}

func (o *OrderController) GetOrder(c *gin.Context) {
	userID := c.GetUint("userID")

	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	var order models.Order
	if err := config.DB.Preload("OrderItems.Product").
		Preload("OrderItems.Product.Images").
		Preload("Payments").
		Preload("Vouchers.Voucher").
		Preload("StatusHistory").
		Where("id = ? AND user_id = ?", orderID, userID).
		First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"order": order})
}

func (o *OrderController) GetOrders(c *gin.Context) {
	userID := c.GetUint("userID")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	var orders []models.Order
	var total int64

	query := config.DB.Model(&models.Order{}).Where("user_id = ?", userID)

	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)
	query.Preload("OrderItems.Product").
		Order("created_at DESC").
		Limit(limit).Offset(offset).
		Find(&orders)

	c.JSON(http.StatusOK, gin.H{
		"orders": orders,
		"total":  total,
		"page":   page,
		"limit":  limit,
	})
}

func (o *OrderController) CancelOrder(c *gin.Context) {
	userID := c.GetUint("userID")

	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	var order models.Order
	if err := config.DB.Where("id = ? AND user_id = ?", orderID, userID).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	// Check if order can be cancelled
	if order.Status == "shipping" || order.Status == "completed" || order.Status == "canceled" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Không thể hủy đơn hàng ở trạng thái này"})
		return
	}

	// Update order status
	order.Status = "canceled"
	now := time.Now()
	order.CanceledAt = &now
	config.DB.Save(&order)

	// Restore stock
	// Simulate stock restore (in real implementation, call inv.Restock)
	var stockLocks []models.StockLock
	config.DB.Where("order_id = ?", order.ID).Find(&stockLocks)

	for _, lock := range stockLocks {
		var product models.Product
		if err := config.DB.First(&product, lock.ProductID); err == nil {
			product.Stock += lock.Quantity
			product.SaleCount -= lock.Quantity
			if product.SaleCount < 0 {
				product.SaleCount = 0
			}
			config.DB.Save(&product)
		}
		config.DB.Delete(&lock)
	}

	// Create status history
	statusHistory := models.OrderStatusHistory{
		OrderID:    order.ID,
		Status:     "canceled",
		Comment:    "Đơn hàng đã bị hủy bởi khách hàng",
		NotifyUser: true,
	}
	config.DB.Create(&statusHistory)

	c.JSON(http.StatusOK, gin.H{"message": "Đơn hàng đã được hủy"})
}

func (o *OrderController) UpdateOrderStatus(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	var req struct {
		Status         string `json:"status" binding:"required"`
		Comment        string `json:"comment"`
		TrackingNumber string `json:"tracking_number"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var order models.Order
	if err := config.DB.First(&order, orderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	oldStatus := order.Status
	order.Status = req.Status

	// Update timestamps based on status
	now := time.Now()
	switch req.Status {
	case "paid":
		order.PaidAt = &now
		order.PaymentStatus = "paid"
	case "processing":
		if order.PaidAt == nil {
			order.PaidAt = &now
			order.PaymentStatus = "paid"
		}
	case "shipping":
		order.ShippedAt = &now
		if req.TrackingNumber != "" {
			order.TrackingNumber = req.TrackingNumber
		}
	case "completed":
		order.DeliveredAt = &now
	}

	config.DB.Save(&order)

	// Create status history
	statusHistory := models.OrderStatusHistory{
		OrderID:    order.ID,
		Status:     req.Status,
		Comment:    req.Comment,
		NotifyUser: true,
	}
	config.DB.Create(&statusHistory)

	// Handle stock based on status
	if req.Status == "paid" && oldStatus != "paid" {
		// Consume stock
		// inv := InventoryController{}
		var stockLocks []models.StockLock
		config.DB.Where("order_id = ? AND is_active = ?", order.ID, true).Find(&stockLocks)

		for _, lock := range stockLocks {
			var product models.Product
			if err := config.DB.First(&product, lock.ProductID); err == nil {
				product.Stock -= lock.Quantity
				product.SaleCount += lock.Quantity
				config.DB.Save(&product)
			}
			lock.IsActive = false
			config.DB.Save(&lock)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Đã cập nhật trạng thái đơn hàng",
		"order":   order,
	})
}

func (o *OrderController) GetOrderStats(c *gin.Context) {
	userID := c.GetUint("userID")

	var stats struct {
		TotalOrders     int64   `json:"total_orders"`
		PendingOrders   int64   `json:"pending_orders"`
		CompletedOrders int64   `json:"completed_orders"`
		CanceledOrders  int64   `json:"canceled_orders"`
		TotalSpent      float64 `json:"total_spent"`
	}

	config.DB.Model(&models.Order{}).Where("user_id = ?", userID).Count(&stats.TotalOrders)
	config.DB.Model(&models.Order{}).Where("user_id = ? AND status = ?", userID, "pending").Count(&stats.PendingOrders)
	config.DB.Model(&models.Order{}).Where("user_id = ? AND status = ?", userID, "completed").Count(&stats.CompletedOrders)
	config.DB.Model(&models.Order{}).Where("user_id = ? AND status = ?", userID, "canceled").Count(&stats.CanceledOrders)

	config.DB.Model(&models.Order{}).Where("user_id = ? AND status != ?", userID, "canceled").
		Select("COALESCE(SUM(total_amount), 0)").Scan(&stats.TotalSpent)

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

func (o *OrderController) Reorder(c *gin.Context) {
	userID := c.GetUint("userID")

	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	var order models.Order
	if err := config.DB.Preload("OrderItems.Product").
		Where("id = ? AND user_id = ?", orderID, userID).
		First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	// Add items back to cart
	var addedItems []map[string]interface{}
	var failedItems []map[string]interface{}

	for _, item := range order.OrderItems {
		// Check if product is still active and has stock
		if !item.Product.IsActive {
			failedItems = append(failedItems, map[string]interface{}{
				"product_name": item.Product.Name,
				"error":        "Sản phẩm không còn khả dụng",
			})
			continue
		}

		if item.Product.Stock < item.Quantity {
			failedItems = append(failedItems, map[string]interface{}{
				"product_name": item.Product.Name,
				"error":        "Không đủ tồn kho",
			})
			continue
		}

		// Check if item already exists in cart
		var existingItem models.CartItem
		result := config.DB.Where("user_id = ? AND product_id = ?", userID, item.ProductID).First(&existingItem)

		if result.Error == nil {
			// Update quantity
			newQuantity := existingItem.Quantity + item.Quantity
			if item.Product.Stock < newQuantity {
				failedItems = append(failedItems, map[string]interface{}{
					"product_name": item.Product.Name,
					"error":        "Số lượng trong giỏ hàng + số lượng đặt lại vượt quá tồn kho",
				})
				continue
			}
			existingItem.Quantity = newQuantity
			config.DB.Save(&existingItem)
		} else {
			// Create new cart item
			cartItem := models.CartItem{
				UserID:    userID,
				ProductID: item.ProductID,
				Quantity:  item.Quantity,
				Price:     item.Price,
			}
			config.DB.Create(&cartItem)
		}

		addedItems = append(addedItems, map[string]interface{}{
			"product_name": item.Product.Name,
			"quantity":     item.Quantity,
		})
	}

	response := gin.H{
		"message": "Đã thêm sản phẩm vào giỏ hàng",
		"added":   addedItems,
	}

	if len(failedItems) > 0 {
		response["partial_failure"] = true
		response["failed"] = failedItems
	}

	c.JSON(http.StatusOK, response)
}

func (o *OrderController) ExportInvoice(c *gin.Context) {
	userID := c.GetUint("userID")

	// Parse order ID
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "ID don hang khong hop le",
		})
		return
	}

	// Get order with all related data
	var order models.Order
	if err := config.DB.
		Preload("User").
		Preload("OrderItems.Product").
		Where("id = ? AND user_id = ?", orderID, userID).
		First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Don hang khong ton tai",
		})
		return
	}

	// Check if order has items
	if len(order.OrderItems) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Don hang khong co san pham",
		})
		return
	}

	// Generate PDF using InvoiceService
	invoiceService := services.NewInvoiceService()
	pdfBytes, err := invoiceService.GenerateInvoicePDF(order)
	if err != nil {
		// Log the actual error for debugging
		fmt.Printf("Error generating PDF: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Khong the tao hoa don PDF",
			"details": err.Error(),
		})
		return
	}

	// Set headers for PDF download
	filename := fmt.Sprintf("invoice_%s.pdf", order.OrderNumber)
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Header("Content-Length", strconv.Itoa(len(pdfBytes)))
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	// Send PDF data
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}
