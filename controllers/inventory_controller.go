package controllers

import (
	"net/http"
	"strconv"
	"time"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type InventoryController struct{}

func (inv *InventoryController) LockStock(c *gin.Context) {
	var req struct {
		OrderID uint `json:"order_id" binding:"required"`
		Items   []struct {
			ProductID uint `json:"product_id" binding:"required"`
			Quantity  int  `json:"quantity" binding:"required"`
		} `json:"items" binding:"required"`
		LockMinutes int `json:"lock_minutes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.LockMinutes <= 0 {
		req.LockMinutes = 30 // Default 30 minutes
	}

	expiresAt := time.Now().Add(time.Duration(req.LockMinutes) * time.Minute)

	var failedItems []map[string]interface{}
	var successItems []models.StockLock

	for _, item := range req.Items {
		// Check product stock
		var product models.Product
		if err := config.DB.First(&product, item.ProductID).Error; err != nil {
			failedItems = append(failedItems, map[string]interface{}{
				"product_id": item.ProductID,
				"error":      "Sản phẩm không tồn tại",
			})
			continue
		}

		// Check if enough stock is available
		var lockedStock int64
		config.DB.Model(&models.StockLock{}).
			Where("product_id = ? AND is_active = ? AND expires_at > ?",
				item.ProductID, true, time.Now()).
			Select("COALESCE(SUM(quantity), 0)").Scan(&lockedStock)

		availableStock := product.Stock - int(lockedStock)
		if availableStock < item.Quantity {
			failedItems = append(failedItems, map[string]interface{}{
				"product_id": item.ProductID,
				"error":      "Không đủ tồn kho. Còn lại: " + strconv.Itoa(availableStock),
			})
			continue
		}

		// Create stock lock
		stockLock := models.StockLock{
			OrderID:   req.OrderID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			ExpiresAt: expiresAt,
			IsActive:  true,
		}

		if err := config.DB.Create(&stockLock).Error; err != nil {
			failedItems = append(failedItems, map[string]interface{}{
				"product_id": item.ProductID,
				"error":      "Không thể khóa tồn kho",
			})
			continue
		}

		successItems = append(successItems, stockLock)
	}

	if len(failedItems) > 0 && len(successItems) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Không thể khóa tồn kho cho bất kỳ sản phẩm nào",
			"failed": failedItems,
		})
		return
	}

	response := gin.H{
		"message": "Đã khóa tồn kho thành công",
		"locked":  successItems,
	}

	if len(failedItems) > 0 {
		response["partial_failure"] = true
		response["failed"] = failedItems
	}

	c.JSON(http.StatusOK, response)
}

func (inv *InventoryController) ReleaseStock(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("order_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	// Find and deactivate all stock locks for this order
	result := config.DB.Model(&models.StockLock{}).
		Where("order_id = ? AND is_active = ?", orderID, true).
		Update("is_active", false)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể giải phóng tồn kho"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":        "Đã giải phóng tồn kho",
		"released_count": result.RowsAffected,
	})
}

func (inv *InventoryController) ConsumeStock(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("order_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	// Get all active stock locks for this order
	var stockLocks []models.StockLock
	if err := config.DB.Where("order_id = ? AND is_active = ?", orderID, true).Find(&stockLocks).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy khóa tồn kho"})
		return
	}

	var failedItems []map[string]interface{}
	var successItems []map[string]interface{}

	for _, lock := range stockLocks {
		// Get product
		var product models.Product
		if err := config.DB.First(&product, lock.ProductID).Error; err != nil {
			failedItems = append(failedItems, map[string]interface{}{
				"product_id": lock.ProductID,
				"error":      "Sản phẩm không tồn tại",
			})
			continue
		}

		// Check if still enough stock
		if product.Stock < lock.Quantity {
			failedItems = append(failedItems, map[string]interface{}{
				"product_id": lock.ProductID,
				"error":      "Không đủ tồn kho. Hiện có: " + strconv.Itoa(product.Stock),
			})
			continue
		}

		// Reduce stock
		product.Stock -= lock.Quantity
		product.SaleCount += lock.Quantity

		if err := config.DB.Save(&product).Error; err != nil {
			failedItems = append(failedItems, map[string]interface{}{
				"product_id": lock.ProductID,
				"error":      "Không thể cập nhật tồn kho",
			})
			continue
		}

		// Deactivate stock lock
		lock.IsActive = false
		config.DB.Save(&lock)

		successItems = append(successItems, map[string]interface{}{
			"product_id":      lock.ProductID,
			"quantity":        lock.Quantity,
			"remaining_stock": product.Stock,
		})
	}

	if len(failedItems) > 0 && len(successItems) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Không thể tiêu thụ tồn kho cho bất kỳ sản phẩm nào",
			"failed": failedItems,
		})
		return
	}

	response := gin.H{
		"message":  "Đã tiêu thụ tồn kho thành công",
		"consumed": successItems,
	}

	if len(failedItems) > 0 {
		response["partial_failure"] = true
		response["failed"] = failedItems
	}

	c.JSON(http.StatusOK, response)
}

func (inv *InventoryController) RestoreStock(c *gin.Context) {
	orderID, err := strconv.ParseUint(c.Param("order_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID đơn hàng không hợp lệ"})
		return
	}

	// Get all stock locks for this order (including inactive ones)
	var stockLocks []models.StockLock
	if err := config.DB.Where("order_id = ?", orderID).Find(&stockLocks).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy khóa tồn kho"})
		return
	}

	var successItems []map[string]interface{}

	for _, lock := range stockLocks {
		// Get product
		var product models.Product
		if err := config.DB.First(&product, lock.ProductID).Error; err != nil {
			continue
		}

		// Restore stock
		product.Stock += lock.Quantity
		product.SaleCount -= lock.Quantity
		if product.SaleCount < 0 {
			product.SaleCount = 0
		}

		if err := config.DB.Save(&product).Error; err == nil {
			successItems = append(successItems, map[string]interface{}{
				"product_id":     lock.ProductID,
				"quantity":       lock.Quantity,
				"restored_stock": product.Stock,
			})
		}

		// Delete stock lock
		config.DB.Delete(&lock)
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Đã khôi phục tồn kho thành công",
		"restored": successItems,
	})
}

func (inv *InventoryController) GetStockStatus(c *gin.Context) {
	productID, err := strconv.ParseUint(c.Param("product_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID sản phẩm không hợp lệ"})
		return
	}

	var product models.Product
	if err := config.DB.First(&product, productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sản phẩm không tồn tại"})
		return
	}

	// Get locked stock
	var lockedStock int64
	config.DB.Model(&models.StockLock{}).
		Where("product_id = ? AND is_active = ? AND expires_at > ?",
			productID, true, time.Now()).
		Select("COALESCE(SUM(quantity), 0)").Scan(&lockedStock)

	availableStock := product.Stock - int(lockedStock)

	// Get recent stock locks
	var recentLocks []models.StockLock
	config.DB.Preload("Order").Where("product_id = ? AND is_active = ?", productID, true).
		Order("expires_at ASC").Limit(10).Find(&recentLocks)

	c.JSON(http.StatusOK, gin.H{
		"product_id":      productID,
		"total_stock":     product.Stock,
		"locked_stock":    lockedStock,
		"available_stock": availableStock,
		"recent_locks":    recentLocks,
	})
}

func (inv *InventoryController) GetExpiredLocks(c *gin.Context) {
	// Get all expired stock locks
	var expiredLocks []models.StockLock
	config.DB.Preload("Order").Preload("Product").
		Where("is_active = ? AND expires_at < ?", true, time.Now()).
		Find(&expiredLocks)

	c.JSON(http.StatusOK, gin.H{
		"expired_locks": expiredLocks,
		"count":         len(expiredLocks),
	})
}

func (inv *InventoryController) CleanupExpiredLocks(c *gin.Context) {
	// Deactivate all expired stock locks
	result := config.DB.Model(&models.StockLock{}).
		Where("is_active = ? AND expires_at < ?", true, time.Now()).
		Update("is_active", false)

	c.JSON(http.StatusOK, gin.H{
		"message":       "Đã dọn dẹp các khóa tồn kho hết hạn",
		"cleaned_count": result.RowsAffected,
	})
}

func (inv *InventoryController) GetInventoryReport(c *gin.Context) {
	// Get low stock products
	var lowStockProducts []models.Product
	config.DB.Where("stock <= ? AND is_active = ?", 10, true).Find(&lowStockProducts)

	// Get out of stock products
	var outOfStockProducts []models.Product
	config.DB.Where("stock = 0 AND is_active = ?", true).Find(&outOfStockProducts)

	// Get total locked stock
	var totalLockedStock int64
	config.DB.Model(&models.StockLock{}).
		Where("is_active = ? AND expires_at > ?", true, time.Now()).
		Select("COALESCE(SUM(quantity), 0)").Scan(&totalLockedStock)

	// Get total products and total stock
	var totalProducts int64
	var totalStock int64
	config.DB.Model(&models.Product{}).Where("is_active = ?", true).Count(&totalProducts)
	config.DB.Model(&models.Product{}).Where("is_active = ?", true).
		Select("COALESCE(SUM(stock), 0)").Scan(&totalStock)

	c.JSON(http.StatusOK, gin.H{
		"total_products":        totalProducts,
		"total_stock":           totalStock,
		"total_locked_stock":    totalLockedStock,
		"available_stock":       int(totalStock) - int(totalLockedStock),
		"low_stock_products":    lowStockProducts,
		"out_of_stock_products": outOfStockProducts,
		"low_stock_count":       len(lowStockProducts),
		"out_of_stock_count":    len(outOfStockProducts),
	})
}

func (inv *InventoryController) UpdateProductStock(c *gin.Context) {
	productID, err := strconv.ParseUint(c.Param("product_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID sản phẩm không hợp lệ"})
		return
	}

	var req struct {
		Stock int `json:"stock" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var product models.Product
	if err := config.DB.First(&product, productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Sản phẩm không tồn tại"})
		return
	}

	oldStock := product.Stock
	product.Stock = req.Stock

	if err := config.DB.Save(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật tồn kho"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Đã cập nhật tồn kho thành công",
		"old_stock": oldStock,
		"new_stock": product.Stock,
	})
}

func (inv *InventoryController) BatchUpdateStock(c *gin.Context) {
	var req struct {
		Items []struct {
			ProductID uint `json:"product_id" binding:"required"`
			Stock     int  `json:"stock" binding:"required"`
		} `json:"items" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var successItems []map[string]interface{}
	var failedItems []map[string]interface{}

	for _, item := range req.Items {
		var product models.Product
		if err := config.DB.First(&product, item.ProductID).Error; err != nil {
			failedItems = append(failedItems, map[string]interface{}{
				"product_id": item.ProductID,
				"error":      "Sản phẩm không tồn tại",
			})
			continue
		}

		oldStock := product.Stock
		product.Stock = item.Stock

		if err := config.DB.Save(&product).Error; err != nil {
			failedItems = append(failedItems, map[string]interface{}{
				"product_id": item.ProductID,
				"error":      "Không thể cập nhật tồn kho",
			})
			continue
		}

		successItems = append(successItems, map[string]interface{}{
			"product_id": item.ProductID,
			"old_stock":  oldStock,
			"new_stock":  product.Stock,
		})
	}

	response := gin.H{
		"message": "Đã cập nhật tồn kho thành công",
		"updated": successItems,
	}

	if len(failedItems) > 0 {
		response["partial_failure"] = true
		response["failed"] = failedItems
	}

	c.JSON(http.StatusOK, response)
}
