package api

import (
	"archive/zip"
	"bytes"
	"fmt"
	"html/template"
	"net/http"
	"os/exec"
	"strconv"
	"time"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type AdminOrderController struct{}

func (aoc *AdminOrderController) GetOrders(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	status := c.Query("status")
	paymentStatus := c.Query("payment_status")
	search := c.Query("search")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	sortBy := c.DefaultQuery("sort_by", "created_at")
	sortOrder := c.DefaultQuery("sort_order", "desc")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	var orders []models.Order
	var total int64

	query := config.DB.Model(&models.Order{})

	// Filter by status
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// Filter by payment status
	if paymentStatus != "" {
		query = query.Where("payment_status = ?", paymentStatus)
	}

	// Search by order number or customer info
	if search != "" {
		query = query.Where("order_number LIKE ? OR shipping_first_name LIKE ? OR shipping_phone LIKE ? OR shipping_email LIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	// Filter by date range
	if startDate != "" {
		if parsedDate, err := time.Parse("2006-01-02", startDate); err == nil {
			query = query.Where("created_at >= ?", parsedDate)
		}
	}

	if endDate != "" {
		if parsedDate, err := time.Parse("2006-01-02", endDate); err == nil {
			query = query.Where("created_at <= ?", parsedDate.Add(24*time.Hour))
		}
	}

	query.Count(&total)

	// Sorting
	orderClause := sortBy + " " + sortOrder
	query.Preload("User").
		Preload("OrderItems.Product").
		Order(orderClause).
		Limit(limit).Offset(offset).
		Find(&orders)

	c.JSON(http.StatusOK, gin.H{
		"orders": orders,
		"total":  total,
		"page":   page,
		"limit":  limit,
	})
}

func (aoc *AdminOrderController) GetOrder(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	var order models.Order
	if err := config.DB.Preload("User").
		Preload("OrderItems.Product").
		Preload("OrderItems.Product.Images").
		Preload("Payments").
		Preload("Vouchers.Voucher").
		Preload("StatusHistory").
		Preload("StockLocks.Product").
		First(&order, orderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"order": order})
}

func (aoc *AdminOrderController) UpdateOrder(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	var order models.Order
	if err := config.DB.First(&order, orderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	var req struct {
		ShippingFirstName  string `json:"shipping_first_name"`
		ShippingLastName   string `json:"shipping_last_name"`
		ShippingPhone      string `json:"shipping_phone"`
		ShippingAddress    string `json:"shipping_address"`
		ShippingCity       string `json:"shipping_city"`
		ShippingDistrict   string `json:"shipping_district"`
		ShippingWard       string `json:"shipping_ward"`
		ShippingPostalCode string `json:"shipping_postal_code"`
		ShippingCountry    string `json:"shipping_country"`
		ShippingMethod     string `json:"shipping_method"`
		PaymentMethod      string `json:"payment_method"`
		TrackingNumber     string `json:"tracking_number"`
		CustomerNotes      string `json:"customer_notes"`
		AdminNotes         string `json:"admin_notes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update fields
	if req.ShippingFirstName != "" {
		order.ShippingFirstName = req.ShippingFirstName
	}
	if req.ShippingLastName != "" {
		order.ShippingLastName = req.ShippingLastName
	}
	if req.ShippingPhone != "" {
		order.ShippingPhone = req.ShippingPhone
	}
	if req.ShippingAddress != "" {
		order.ShippingAddress = req.ShippingAddress
	}
	if req.ShippingCity != "" {
		order.ShippingCity = req.ShippingCity
	}
	if req.ShippingDistrict != "" {
		order.ShippingDistrict = req.ShippingDistrict
	}
	if req.ShippingWard != "" {
		order.ShippingWard = req.ShippingWard
	}
	if req.ShippingPostalCode != "" {
		order.ShippingPostalCode = req.ShippingPostalCode
	}
	if req.ShippingCountry != "" {
		order.ShippingCountry = req.ShippingCountry
	}
	// if req.ShippingMethod != "" {
	// 	if methodID, err := strconv.ParseUint(req.ShippingMethod, 10, 32); err == nil {
	// 		order.ShippingMethodID = uint(methodID)
	// 	}
	// }
	if req.PaymentMethod != "" {
		order.PaymentMethod = req.PaymentMethod
	}
	if req.TrackingNumber != "" {
		order.TrackingNumber = req.TrackingNumber
	}
	if req.CustomerNotes != "" {
		order.CustomerNotes = req.CustomerNotes
	}
	if req.AdminNotes != "" {
		order.AdminNotes = req.AdminNotes
	}

	if err := config.DB.Save(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật đơn hàng"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Đã cập nhật đơn hàng thành công",
		"order":   order,
	})
}

func (aoc *AdminOrderController) UpdateOrderStatus(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	var req struct {
		Status         string `json:"status" binding:"required"`
		PaymentStatus  string `json:"payment_status"`
		Comment        string `json:"comment"`
		TrackingNumber string `json:"tracking_number"`
		NotifyUser     bool   `json:"notify_user"`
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
	// oldPaymentStatus := order.PaymentStatus

	// Update status
	order.Status = req.Status
	if req.PaymentStatus != "" {
		order.PaymentStatus = req.PaymentStatus
	}
	if req.TrackingNumber != "" {
		order.TrackingNumber = req.TrackingNumber
	}

	// Update timestamps based on status
	now := time.Now()
	switch req.Status {
	case "paid":
		if order.PaidAt == nil {
			order.PaidAt = &now
		}
		if order.PaymentStatus == "pending" {
			order.PaymentStatus = "paid"
		}
	case "processing":
		if order.PaidAt == nil {
			order.PaidAt = &now
			order.PaymentStatus = "paid"
		}
	case "shipping":
		order.ShippedAt = &now
		if order.TrackingNumber == "" && req.TrackingNumber != "" {
			order.TrackingNumber = req.TrackingNumber
		}
	case "completed":
		order.DeliveredAt = &now
	case "canceled":
		order.CanceledAt = &now
	}

	if err := config.DB.Save(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật trạng thái đơn hàng"})
		return
	}

	// Create status history
	statusHistory := models.OrderStatusHistory{
		OrderID:    order.ID,
		Status:     req.Status,
		Comment:    req.Comment,
		NotifyUser: req.NotifyUser,
		CreatedBy:  0, // Admin user ID (get from context in real implementation)
	}
	config.DB.Create(&statusHistory)

	// Handle stock based on status
	if req.Status == "paid" && oldStatus != "paid" {
		// Consume stock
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

	if req.Status == "canceled" && oldStatus != "canceled" {
		// Restore stock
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
	}

	// Send notification if requested
	// if req.NotifyUser {
	// 	notificationController := NotificationController{}
	// 	notificationController.SendOrderNotification(c)
	// }

	c.JSON(http.StatusOK, gin.H{
		"message": "Đã cập nhật trạng thái đơn hàng",
		"order":   order,
	})
}

func (aoc *AdminOrderController) DeleteOrder(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	var order models.Order
	if err := config.DB.First(&order, orderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	// Only allow deletion of canceled orders
	if order.Status != "canceled" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Chỉ có thể xóa đơn hàng đã hủy"})
		return
	}

	// Restore stock before deletion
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
	}

	// Delete order (cascade delete will handle related records)
	if err := config.DB.Delete(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể xóa đơn hàng"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã xóa đơn hàng thành công"})
}

func (aoc *AdminOrderController) GetOrderStatistics(c *gin.Context) {
	// Get date range from query params
	startDate := c.DefaultQuery("start_date", "")
	endDate := c.DefaultQuery("end_date", "")

	var start, end time.Time
	var err error

	if startDate == "" {
		start = time.Now().AddDate(0, -1, 0) // Default: last month
	} else {
		start, err = time.Parse("2006-01-02", startDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Ngày bắt đầu không hợp lệ"})
			return
		}
	}

	if endDate == "" {
		end = time.Now()
	} else {
		end, err = time.Parse("2006-01-02", endDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Ngày kết thúc không hợp lệ"})
			return
		}
		end = end.Add(24 * time.Hour)
	}

	var stats struct {
		TotalOrders       int64   `json:"total_orders"`
		PendingOrders     int64   `json:"pending_orders"`
		ProcessingOrders  int64   `json:"processing_orders"`
		ShippingOrders    int64   `json:"shipping_orders"`
		CompletedOrders   int64   `json:"completed_orders"`
		CanceledOrders    int64   `json:"canceled_orders"`
		TotalRevenue      float64 `json:"total_revenue"`
		AverageOrderValue float64 `json:"average_order_value"`
		PendingPayments   int64   `json:"pending_payments"`
		FailedPayments    int64   `json:"failed_payments"`
	}

	// Order counts by status
	config.DB.Model(&models.Order{}).Where("created_at BETWEEN ? AND ?", start, end).Count(&stats.TotalOrders)
	config.DB.Model(&models.Order{}).Where("status = ? AND created_at BETWEEN ? AND ?", "pending", start, end).Count(&stats.PendingOrders)
	config.DB.Model(&models.Order{}).Where("status = ? AND created_at BETWEEN ? AND ?", "processing", start, end).Count(&stats.ProcessingOrders)
	config.DB.Model(&models.Order{}).Where("status = ? AND created_at BETWEEN ? AND ?", "shipping", start, end).Count(&stats.ShippingOrders)
	config.DB.Model(&models.Order{}).Where("status = ? AND created_at BETWEEN ? AND ?", "completed", start, end).Count(&stats.CompletedOrders)
	config.DB.Model(&models.Order{}).Where("status = ? AND created_at BETWEEN ? AND ?", "canceled", start, end).Count(&stats.CanceledOrders)

	// Payment status counts
	config.DB.Model(&models.Order{}).Where("payment_status = ? AND created_at BETWEEN ? AND ?", "pending", start, end).Count(&stats.PendingPayments)
	config.DB.Model(&models.Order{}).Where("payment_status = ? AND created_at BETWEEN ? AND ?", "failed", start, end).Count(&stats.FailedPayments)

	// Revenue calculations
	config.DB.Model(&models.Order{}).
		Where("status != ? AND created_at BETWEEN ? AND ?", "canceled", start, end).
		Select("COALESCE(SUM(total_amount), 0)").Scan(&stats.TotalRevenue)

	if stats.TotalOrders > 0 {
		stats.AverageOrderValue = stats.TotalRevenue / float64(stats.TotalOrders)
	}

	c.JSON(http.StatusOK, gin.H{"statistics": stats})
}

func (aoc *AdminOrderController) GetTopSellingProducts(c *gin.Context) {
	startDate := c.DefaultQuery("start_date", "")
	endDate := c.DefaultQuery("end_date", "")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	var start, end time.Time
	var err error

	if startDate == "" {
		start = time.Now().AddDate(0, -1, 0)
	} else {
		start, err = time.Parse("2006-01-02", startDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Ngày bắt đầu không hợp lệ"})
			return
		}
	}

	if endDate == "" {
		end = time.Now()
	} else {
		end, err = time.Parse("2006-01-02", endDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Ngày kết thúc không hợp lệ"})
			return
		}
		end = end.Add(24 * time.Hour)
	}

	if limit < 1 || limit > 100 {
		limit = 10
	}

	var topProducts []struct {
		ProductID   uint    `json:"product_id"`
		ProductName string  `json:"product_name"`
		Quantity    int     `json:"quantity"`
		Revenue     float64 `json:"revenue"`
		Orders      int     `json:"orders"`
	}

	config.DB.Raw(`
		SELECT 
			p.id as product_id,
			p.name as product_name,
			SUM(oi.quantity) as quantity,
			SUM(oi.quantity * oi.price) as revenue,
			COUNT(DISTINCT oi.order_id) as orders
		FROM order_items oi
		JOIN orders o ON oi.order_id = o.id
		JOIN products p ON oi.product_id = p.id
		WHERE o.created_at BETWEEN ? AND ? AND o.status != 'canceled'
		GROUP BY p.id, p.name
		ORDER BY quantity DESC
		LIMIT ?
	`, start, end, limit).Scan(&topProducts)

	c.JSON(http.StatusOK, gin.H{"top_products": topProducts})
}

func (aoc *AdminOrderController) BulkUpdateStatus(c *gin.Context) {
	var req struct {
		OrderIDs   []uint `json:"order_ids" binding:"required"`
		Status     string `json:"status" binding:"required"`
		Comment    string `json:"comment"`
		NotifyUser bool   `json:"notify_user"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var successCount int
	var failedCount int
	var failedOrders []uint

	for _, orderID := range req.OrderIDs {
		var order models.Order
		if err := config.DB.First(&order, orderID).Error; err != nil {
			failedCount++
			failedOrders = append(failedOrders, orderID)
			continue
		}

		oldStatus := order.Status
		order.Status = req.Status

		// Update timestamps
		now := time.Now()
		switch req.Status {
		case "paid":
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

		if err := config.DB.Save(&order).Error; err != nil {
			failedCount++
			failedOrders = append(failedOrders, orderID)
			continue
		}

		// Create status history
		statusHistory := models.OrderStatusHistory{
			OrderID:    orderID,
			Status:     req.Status,
			Comment:    req.Comment,
			NotifyUser: req.NotifyUser,
			CreatedBy:  0,
		}
		config.DB.Create(&statusHistory)

		// Handle stock changes
		if req.Status == "paid" && oldStatus != "paid" {
			var stockLocks []models.StockLock
			config.DB.Where("order_id = ? AND is_active = ?", orderID, true).Find(&stockLocks)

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

		successCount++
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Đã cập nhật trạng thái hàng loạt",
		"success_count": successCount,
		"failed_count":  failedCount,
		"failed_orders": failedOrders,
		"total_count":   len(req.OrderIDs),
	})
}

func (aoc *AdminOrderController) ExportOrders(c *gin.Context) {
	format := c.DefaultQuery("format", "csv")
	status := c.Query("status")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	var orders []models.Order
	query := config.DB.Preload("User").Preload("OrderItems.Product")

	// Apply filters
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if startDate != "" {
		if parsedDate, err := time.Parse("2006-01-02", startDate); err == nil {
			query = query.Where("created_at >= ?", parsedDate)
		}
	}

	if endDate != "" {
		if parsedDate, err := time.Parse("2006-01-02", endDate); err == nil {
			query = query.Where("created_at <= ?", parsedDate.Add(24*time.Hour))
		}
	}

	query.Order("created_at DESC").Find(&orders)

	switch format {
	case "csv":
		c.Header("Content-Type", "text/csv")
		c.Header("Content-Disposition", "attachment; filename=orders_export.csv")

		csv := "Order Number,Customer,Email,Phone,Status,Payment Status,Total Amount,Payment Method,Shipping Method,Created At\n"
		for _, order := range orders {
			customerName := order.ShippingFirstName + " " + order.ShippingLastName
			if customerName == " " {
				customerName = order.User.FirstName + " " + order.User.LastName
			}

			shippingMethod := ""
			if order.ShippingMethod.Name != "" {
				shippingMethod = order.ShippingMethod.Name
			}

			csv += order.OrderNumber + "," + customerName + "," + order.User.Email + "," +
				order.ShippingPhone + "," + order.Status + "," + order.PaymentStatus + "," +
				strconv.FormatFloat(order.TotalAmount, 'f', 0, 64) + "," + order.PaymentMethod +
				"," + shippingMethod + "," + order.CreatedAt.Format("2006-01-02 15:04:05") + "\n"
		}
		c.String(http.StatusOK, csv)

	case "json":
		c.JSON(http.StatusOK, gin.H{"orders": orders})

	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Định dạng không hợp lệ"})
	}
}

func (aoc *AdminOrderController) GetOrderNotes(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	var order models.Order
	if err := config.DB.First(&order, orderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	notes := map[string]interface{}{
		"customer_notes": order.CustomerNotes,
		"admin_notes":    order.AdminNotes,
	}

	c.JSON(http.StatusOK, gin.H{"notes": notes})
}

func (aoc *AdminOrderController) UpdateOrderNotes(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	var req struct {
		CustomerNotes string `json:"customer_notes"`
		AdminNotes    string `json:"admin_notes"`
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

	order.CustomerNotes = req.CustomerNotes
	order.AdminNotes = req.AdminNotes

	if err := config.DB.Save(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật ghi chú"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Đã cập nhật ghi chú thành công",
		"notes": map[string]interface{}{
			"customer_notes": order.CustomerNotes,
			"admin_notes":    order.AdminNotes,
		},
	})
}

func (aoc *AdminOrderController) ExportInvoice(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	var order models.Order
	if err := config.DB.Preload("User").
		Preload("OrderItems.Product").
		Preload("OrderItems.Product.Images").
		Preload("Payments").
		Preload("Vouchers.Voucher").
		Preload("StatusHistory").
		Preload("StockLocks.Product").
		First(&order, orderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	// Prepare template data
	templateData := gin.H{
		"Order":          order,
		"InvoiceDate":    time.Now(),
		"CompanyName":    config.C.CompanyName,
		"CompanyAddress": config.C.CompanyAddress,
		"CompanyPhone":   config.C.CompanyPhone,
		"CompanyEmail":   config.C.CompanyEmail,
		"CompanyLogo":    config.C.CompanyLogo,
		"TaxRate":        config.C.TaxRate,
	}

	// Render HTML template
	tmpl := template.New("invoice").Funcs(template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
		"sub": func(a, b int) int {
			return a - b
		},
		"mul": func(a, b float64) float64 {
			return a * b
		},
		"float64": func(i int) float64 {
			return float64(i)
		},
	})

	tmpl, err = tmpl.ParseFiles("templates/admin/orders/invoice.html")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tải template hóa đơn"})
		return
	}

	var htmlBuffer bytes.Buffer
	if err := tmpl.ExecuteTemplate(&htmlBuffer, "invoice", templateData); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tạo template hóa đơn"})
		return
	}

	// Generate PDF using wkhtmltopdf
	cmd := exec.Command("wkhtmltopdf", "-", "-")
	cmd.Stdin = &htmlBuffer

	var pdfBuffer bytes.Buffer
	cmd.Stdout = &pdfBuffer
	cmd.Stderr = &bytes.Buffer{} // Suppress stderr

	if err := cmd.Run(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tạo PDF"})
		return
	}

	// Set headers for PDF download
	filename := fmt.Sprintf("invoice_%s.pdf", order.OrderNumber)
	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Length", strconv.Itoa(pdfBuffer.Len()))

	c.Data(http.StatusOK, "application/pdf", pdfBuffer.Bytes())
}

func (aoc *AdminOrderController) ExportBulkInvoices(c *gin.Context) {
	var req struct {
		OrderIDs []uint `json:"order_ids" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(req.OrderIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Không có đơn hàng nào được chọn"})
		return
	}

	if len(req.OrderIDs) > 50 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Không thể xuất quá 50 hóa đơn cùng lúc"})
		return
	}

	// Create ZIP buffer
	var zipBuffer bytes.Buffer
	zipWriter := zip.NewWriter(&zipBuffer)

	// Template for invoice
	tmpl := template.New("invoice").Funcs(template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
		"sub": func(a, b int) int {
			return a - b
		},
		"mul": func(a, b float64) float64 {
			return a * b
		},
		"float64": func(i int) float64 {
			return float64(i)
		},
	})

	tmpl, err := tmpl.ParseFiles("/templates/admin/orders/invoice.html")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tải template hóa đơn"})
		return
	}

	for _, orderID := range req.OrderIDs {
		var order models.Order
		if err := config.DB.Preload("User").
			Preload("OrderItems.Product").
			Preload("OrderItems.Product.Images").
			Preload("Payments").
			Preload("Vouchers.Voucher").
			Preload("StatusHistory").
			Preload("StockLocks.Product").
			First(&order, orderID).Error; err != nil {
			continue // Skip invalid orders
		}

		// Prepare template data
		templateData := gin.H{
			"Order":          order,
			"InvoiceDate":    time.Now(),
			"CompanyName":    config.C.CompanyName,
			"CompanyAddress": config.C.CompanyAddress,
			"CompanyPhone":   config.C.CompanyPhone,
			"CompanyEmail":   config.C.CompanyEmail,
			"CompanyLogo":    config.C.CompanyLogo,
			"TaxRate":        config.C.TaxRate,
		}

		// Render HTML template
		var htmlBuffer bytes.Buffer
		if err := tmpl.ExecuteTemplate(&htmlBuffer, "invoice", templateData); err != nil {
			continue // Skip if template fails
		}

		// Generate PDF using wkhtmltopdf
		cmd := exec.Command("wkhtmltopdf", "-", "-")
		cmd.Stdin = &htmlBuffer

		var pdfBuffer bytes.Buffer
		cmd.Stdout = &pdfBuffer
		cmd.Stderr = &bytes.Buffer{} // Suppress stderr

		if err := cmd.Run(); err != nil {
			continue // Skip if PDF generation fails
		}

		// Add PDF to ZIP
		filename := fmt.Sprintf("invoice_%s.pdf", order.OrderNumber)
		zipFile, err := zipWriter.Create(filename)
		if err != nil {
			continue
		}
		_, err = zipFile.Write(pdfBuffer.Bytes())
		if err != nil {
			continue
		}
	}

	// Close ZIP writer
	if err := zipWriter.Close(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tạo file ZIP"})
		return
	}

	// Set headers for ZIP download
	filename := fmt.Sprintf("invoices_bulk_%d.zip", time.Now().Unix())
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Length", strconv.Itoa(zipBuffer.Len()))

	c.Data(http.StatusOK, "application/zip", zipBuffer.Bytes())
}
