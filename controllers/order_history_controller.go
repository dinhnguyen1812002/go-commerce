package controllers

import (
	"net/http"
	"strconv"
	"time"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type OrderHistoryController struct{}

func (oh *OrderHistoryController) GetOrderHistory(c *gin.Context) {
	userID := c.GetUint("userID")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	sortBy := c.DefaultQuery("sort_by", "created_at")
	sortOrder := c.DefaultQuery("sort_order", "desc")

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

	// Filter by status
	if status != "" {
		query = query.Where("status = ?", status)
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
	query.Preload("OrderItems.Product").
		Preload("OrderItems.Product.Images").
		Preload("Payments").
		Preload("Vouchers.Voucher").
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

func (oh *OrderHistoryController) GetOrderDetail(c *gin.Context) {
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
		Preload("StockLocks.Product").
		Where("id = ? AND user_id = ?", orderID, userID).
		First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"order": order})
}

func (oh *OrderHistoryController) GetOrderTimeline(c *gin.Context) {
	userID := c.GetUint("userID")

	orderID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	// Verify order belongs to user
	var order models.Order
	if err := config.DB.Where("id = ? AND user_id = ?", orderID, userID).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	var timeline []map[string]interface{}

	// Add order creation
	timeline = append(timeline, map[string]interface{}{
		"timestamp":   order.CreatedAt,
		"status":      "created",
		"title":       "Đơn hàng được tạo",
		"description": "Đơn hàng #" + order.OrderNumber + " đã được tạo thành công",
		"icon":        "shopping-cart",
		"completed":   true,
	})

	// Add payment status
	if order.PaidAt != nil {
		timeline = append(timeline, map[string]interface{}{
			"timestamp":   *order.PaidAt,
			"status":      "paid",
			"title":       "Thanh toán thành công",
			"description": "Đơn hàng đã được thanh toán bằng " + order.PaymentMethod,
			"icon":        "credit-card",
			"completed":   true,
		})
	}

	// Add shipping status
	if order.ShippedAt != nil {
		title := "Đang giao hàng"
		description := "Đơn hàng đang được giao đến bạn"
		if order.TrackingNumber != "" {
			description += ". Mã vận đơn: " + order.TrackingNumber
		}

		timeline = append(timeline, map[string]interface{}{
			"timestamp":   *order.ShippedAt,
			"status":      "shipping",
			"title":       title,
			"description": description,
			"icon":        "truck",
			"completed":   true,
		})
	}

	// Add delivery status
	if order.DeliveredAt != nil {
		timeline = append(timeline, map[string]interface{}{
			"timestamp":   *order.DeliveredAt,
			"status":      "completed",
			"title":       "Giao hàng thành công",
			"description": "Đơn hàng đã được giao thành công",
			"icon":        "check-circle",
			"completed":   true,
		})
	}

	// Add cancellation status
	if order.CanceledAt != nil {
		timeline = append(timeline, map[string]interface{}{
			"timestamp":   *order.CanceledAt,
			"status":      "canceled",
			"title":       "Đơn hàng đã hủy",
			"description": "Đơn hàng đã bị hủy",
			"icon":        "times-circle",
			"completed":   true,
		})
	}

	// Add status history
	var statusHistory []models.OrderStatusHistory
	config.DB.Where("order_id = ?", orderID).Order("created_at ASC").Find(&statusHistory)

	for _, history := range statusHistory {
		timeline = append(timeline, map[string]interface{}{
			"timestamp":   history.CreatedAt,
			"status":      history.Status,
			"title":       getStatusTitle(history.Status),
			"description": history.Comment,
			"icon":        getStatusIcon(history.Status),
			"completed":   true,
		})
	}

	c.JSON(http.StatusOK, gin.H{"timeline": timeline})
}

func (oh *OrderHistoryController) GetOrderStatistics(c *gin.Context) {
	userID := c.GetUint("userID")

	// Get date range from query params
	startDate := c.DefaultQuery("start_date", "")
	endDate := c.DefaultQuery("end_date", "")

	var start, end time.Time
	var err error

	if startDate == "" {
		start = time.Now().AddDate(0, -12, 0) // Default: last 12 months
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
		end = end.Add(24 * time.Hour) // Include the entire end date
	}

	var stats struct {
		TotalOrders        int64                    `json:"total_orders"`
		CompletedOrders    int64                    `json:"completed_orders"`
		CanceledOrders     int64                    `json:"canceled_orders"`
		TotalAmount        float64                  `json:"total_amount"`
		AverageOrderValue  float64                  `json:"average_order_value"`
		MostOrderedProduct map[string]interface{}   `json:"most_ordered_product"`
		MonthlyStats       []map[string]interface{} `json:"monthly_stats"`
	}

	// Total orders
	config.DB.Model(&models.Order{}).
		Where("user_id = ? AND created_at BETWEEN ? AND ?", userID, start, end).
		Count(&stats.TotalOrders)

	// Completed orders
	config.DB.Model(&models.Order{}).
		Where("user_id = ? AND status = ? AND created_at BETWEEN ? AND ?", userID, "completed", start, end).
		Count(&stats.CompletedOrders)

	// Canceled orders
	config.DB.Model(&models.Order{}).
		Where("user_id = ? AND status = ? AND created_at BETWEEN ? AND ?", userID, "canceled", start, end).
		Count(&stats.CanceledOrders)

	// Total amount
	config.DB.Model(&models.Order{}).
		Where("user_id = ? AND status != ? AND created_at BETWEEN ? AND ?", userID, "canceled", start, end).
		Select("COALESCE(SUM(total_amount), 0)").Scan(&stats.TotalAmount)

	// Average order value
	if stats.TotalOrders > 0 {
		stats.AverageOrderValue = stats.TotalAmount / float64(stats.TotalOrders)
	}

	// Most ordered product
	var mostOrderedProduct struct {
		ProductName string `json:"product_name"`
		Quantity    int    `json:"quantity"`
	}

	config.DB.Raw(`
		SELECT p.name as product_name, SUM(oi.quantity) as quantity
		FROM orders o
		JOIN order_items oi ON o.id = oi.order_id
		JOIN products p ON oi.product_id = p.id
		WHERE o.user_id = ? AND o.created_at BETWEEN ? AND ?
		GROUP BY p.id, p.name
		ORDER BY quantity DESC
		LIMIT 1
	`, userID, start, end).Scan(&mostOrderedProduct)

	if mostOrderedProduct.ProductName != "" {
		stats.MostOrderedProduct = map[string]interface{}{
			"name":     mostOrderedProduct.ProductName,
			"quantity": mostOrderedProduct.Quantity,
		}
	}

	// Monthly statistics
	var monthlyStats []struct {
		Month  string  `json:"month"`
		Orders int64   `json:"orders"`
		Amount float64 `json:"amount"`
	}

	config.DB.Raw(`
		SELECT 
			DATE_FORMAT(created_at, '%Y-%m') as month,
			COUNT(*) as orders,
			COALESCE(SUM(total_amount), 0) as amount
		FROM orders
		WHERE user_id = ? AND created_at BETWEEN ? AND ?
		GROUP BY DATE_FORMAT(created_at, '%Y-%m')
		ORDER BY month ASC
	`, userID, start, end).Scan(&monthlyStats)

	for _, stat := range monthlyStats {
		stats.MonthlyStats = append(stats.MonthlyStats, map[string]interface{}{
			"month":  stat.Month,
			"orders": stat.Orders,
			"amount": stat.Amount,
		})
	}

	c.JSON(http.StatusOK, gin.H{"statistics": stats})
}

func (oh *OrderHistoryController) GetReorderableItems(c *gin.Context) {
	userID := c.GetUint("userID")

	// Get products that user has ordered before
	var reorderableItems []map[string]interface{}

	config.DB.Raw(`
		SELECT DISTINCT p.id, p.name, p.price, p.image_url, p.stock, p.is_active,
			   COUNT(oi.id) as order_count,
			   SUM(oi.quantity) as total_quantity,
			   MAX(o.created_at) as last_ordered
		FROM orders o
		JOIN order_items oi ON o.id = oi.order_id
		JOIN products p ON oi.product_id = p.id
		WHERE o.user_id = ? AND o.status != 'canceled'
		GROUP BY p.id, p.name, p.price, p.image_url, p.stock, p.is_active
		HAVING p.is_active = true AND p.stock > 0
		ORDER BY last_ordered DESC, order_count DESC
		LIMIT 50
	`, userID).Scan(&reorderableItems)

	c.JSON(http.StatusOK, gin.H{"items": reorderableItems})
}

func (oh *OrderHistoryController) ExportOrderHistory(c *gin.Context) {
	userID := c.GetUint("userID")

	format := c.DefaultQuery("format", "json")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	var orders []models.Order
	query := config.DB.Preload("OrderItems.Product").
		Where("user_id = ?", userID)

	// Apply date filters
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
		// Generate CSV
		c.Header("Content-Type", "text/csv")
		c.Header("Content-Disposition", "attachment; filename=order_history.csv")

		csv := "Order Number,Date,Status,Total Amount,Payment Method,Items\n"
		for _, order := range orders {
			items := ""
			for _, item := range order.OrderItems {
				if items != "" {
					items += "; "
				}
				items += item.Product.Name + " (" + strconv.Itoa(item.Quantity) + ")"
			}
			csv += order.OrderNumber + "," + order.CreatedAt.Format("2006-01-02") + "," +
				order.Status + "," + strconv.FormatFloat(order.TotalAmount, 'f', 0, 64) +
				"," + order.PaymentMethod + ",\"" + items + "\"\n"
		}
		c.String(http.StatusOK, csv)

	case "json":
		c.JSON(http.StatusOK, gin.H{"orders": orders})

	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Định dạng không hợp lệ"})
	}
}

func (oh *OrderHistoryController) GetFavoriteProducts(c *gin.Context) {
	userID := c.GetUint("userID")

	var favoriteProducts []map[string]interface{}

	config.DB.Raw(`
		SELECT p.id, p.name, p.price, p.image_url, p.stock, p.is_active,
			   COUNT(DISTINCT o.id) as order_count,
			   SUM(oi.quantity) as total_quantity,
			   MAX(o.created_at) as last_ordered
		FROM orders o
		JOIN order_items oi ON o.id = oi.order_id
		JOIN products p ON oi.product_id = p.id
		WHERE o.user_id = ? AND o.status != 'canceled' AND p.is_active = true
		GROUP BY p.id, p.name, p.price, p.image_url, p.stock, p.is_active
		HAVING order_count >= 2
		ORDER BY order_count DESC, total_quantity DESC
		LIMIT 20
	`, userID).Scan(&favoriteProducts)

	c.JSON(http.StatusOK, gin.H{"favorite_products": favoriteProducts})
}

// Helper functions
func getStatusTitle(status string) string {
	statusTitles := map[string]string{
		"pending":    "Chờ xác nhận",
		"paid":       "Đã thanh toán",
		"processing": "Đang xử lý",
		"shipping":   "Đang giao hàng",
		"completed":  "Đã hoàn thành",
		"canceled":   "Đã hủy",
		"refunded":   "Đã hoàn tiền",
	}

	if title, exists := statusTitles[status]; exists {
		return title
	}
	return status
}

func getStatusIcon(status string) string {
	statusIcons := map[string]string{
		"pending":    "clock",
		"paid":       "credit-card",
		"processing": "cog",
		"shipping":   "truck",
		"completed":  "check-circle",
		"canceled":   "times-circle",
		"refunded":   "undo",
	}

	if icon, exists := statusIcons[status]; exists {
		return icon
	}
	return "info-circle"
}
