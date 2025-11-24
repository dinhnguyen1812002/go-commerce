package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"strconv"
	"time"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type NotificationController struct{}

func (n *NotificationController) SendOrderNotification(c *gin.Context) {
	var req struct {
		OrderID uint   `json:"order_id" binding:"required"`
		Status  string `json:"status" binding:"required"`
		Message string `json:"message" binding:"required"`
		Channel string `json:"channel" binding:"required,oneof=email sms websocket"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var order models.Order
	if err := config.DB.Preload("User").First(&order, req.OrderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	var success bool
	var err error

	switch req.Channel {
	case "email":
		success, err = n.sendEmailNotification(order, req.Status, req.Message)
	case "sms":
		success, err = n.sendSMSNotification(order, req.Status, req.Message)
	case "websocket":
		success, err = n.sendWebSocketNotification(order, req.Status, req.Message)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Kênh thông báo không hợp lệ"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể gửi thông báo: " + err.Error()})
		return
	}

	if !success {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gửi thông báo thất bại"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã gửi thông báo thành công"})
}

func (n *NotificationController) sendEmailNotification(order models.Order, status, message string) (bool, error) {
	// Email configuration
	smtpHost := "smtp.gmail.com"
	smtpPort := "587"
	smtpUsername := "your-email@gmail.com"
	smtpPassword := "your-app-password"

	// Prepare email content
	subject := fmt.Sprintf("Cập nhật đơn hàng #%s - %s", order.OrderNumber, status)

	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>Cập nhật đơn hàng #%s</h2>
			<p>Xin chào %s %s,</p>
			<p>Đơn hàng của bạn đã được cập nhật với trạng thái mới: <strong>%s</strong></p>
			<p>%s</p>
			
			<h3>Chi tiết đơn hàng:</h3>
			<ul>
				<li>Mã đơn hàng: %s</li>
				<li>Tổng tiền: %.0f VNĐ</li>
				<li>Phương thức thanh toán: %s</li>
				<li>Phương thức vận chuyển: %s</li>
			</ul>
			
			<p>Cảm ơn bạn đã mua sắm tại cửa hàng của chúng tôi!</p>
			<p>Trân trọng,<br>Đội ngũ hỗ trợ khách hàng</p>
		</body>
		</html>
	`, order.OrderNumber, order.User.FirstName, order.User.LastName, status, message,
		order.OrderNumber, order.TotalAmount, order.PaymentMethod, order.ShippingMethod)

	// Create email message
	msg := fmt.Sprintf("To: %s\r\nSubject: %s\r\nMIME-version: 1.0\r\nContent-Type: text/html; charset=\"UTF-8\"\r\n\r\n%s",
		order.User.Email, subject, body)

	// Send email
	auth := smtp.PlainAuth("", smtpUsername, smtpPassword, smtpHost)
	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, smtpUsername, []string{order.User.Email}, []byte(msg))

	if err != nil {
		return false, err
	}

	return true, nil
}

func (n *NotificationController) sendSMSNotification(order models.Order, status, message string) (bool, error) {
	// SMS configuration (using a mock SMS service)
	smsAPIKey := "your-sms-api-key"
	smsAPIURL := "https://api.sms-service.com/send"

	// Prepare SMS content
	smsMessage := fmt.Sprintf("Cua hang E-commerce: Don hang #%s da duoc cap nhat trang thai: %s. %s. Cam on quy khach!",
		order.OrderNumber, status, message)

	// Create SMS request
	smsReq := map[string]interface{}{
		"api_key": smsAPIKey,
		"phone":   order.User.Phone,
		"message": smsMessage,
	}

	jsonData, err := json.Marshal(smsReq)
	if err != nil {
		return false, err
	}

	// Send SMS (mock implementation)
	// In real implementation, you would make an HTTP request to SMS service
	_, err = http.Post(smsAPIURL, "application/json", bytes.NewBuffer(jsonData))

	// For demo purposes, we'll just log the message
	fmt.Printf("SMS to %s: %s\n", order.User.Phone, smsMessage)

	return true, nil
}

func (n *NotificationController) sendWebSocketNotification(order models.Order, status, message string) (bool, error) {
	// WebSocket notification (mock implementation)
	notification := map[string]interface{}{
		"type":         "order_update",
		"order_id":     order.ID,
		"order_number": order.OrderNumber,
		"status":       status,
		"message":      message,
		"timestamp":    time.Now().Unix(),
		"user_id":      order.UserID,
	}

	// In a real implementation, you would:
	// 1. Find active WebSocket connections for this user
	// 2. Send the notification through WebSocket
	// 3. Store notification in database if user is offline

	// For demo purposes, we'll just log the notification
	notificationJSON, _ := json.Marshal(notification)
	fmt.Printf("WebSocket notification for user %d: %s\n", order.UserID, string(notificationJSON))

	return true, nil
}

func (n *NotificationController) GetNotifications(c *gin.Context) {
	userID := c.GetUint("userID")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	unreadOnly := c.DefaultQuery("unread_only", "false")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	// For demo, we'll use order status history as notifications
	var notifications []models.OrderStatusHistory
	var total int64

	query := config.DB.Model(&models.OrderStatusHistory{}).
		Joins("JOIN orders ON order_status_history.order_id = orders.id").
		Where("orders.user_id = ? AND notify_user = ?", userID, true)

	if unreadOnly == "true" {
		// In a real implementation, you would have a read status field
		// For now, we'll get recent notifications
		query = query.Where("order_status_history.created_at > ?", time.Now().Add(-24*time.Hour))
	}

	query.Count(&total)
	query.Preload("Order").
		Order("order_status_history.created_at DESC").
		Limit(limit).Offset(offset).
		Find(&notifications)

	c.JSON(http.StatusOK, gin.H{
		"notifications": notifications,
		"total":         total,
		"page":          page,
		"limit":         limit,
	})
}

func (n *NotificationController) MarkAsRead(c *gin.Context) {
	_, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID thông báo không hợp lệ"})
		return
	}

	// In a real implementation, you would have a notifications table with read status
	// For now, we'll just return success
	c.JSON(http.StatusOK, gin.H{"message": "Đã đánh dấu là đã đọc"})
}

func (n *NotificationController) MarkAllAsRead(c *gin.Context) {
	// In a real implementation, you would update all notifications for this user
	// For now, we'll just return success
	c.JSON(http.StatusOK, gin.H{"message": "Đã đánh dấu tất cả là đã đọc"})
}

func (n *NotificationController) GetUnreadCount(c *gin.Context) {
	userID := c.GetUint("userID")

	// In a real implementation, you would count unread notifications
	// For now, we'll count recent order status changes
	var count int64
	config.DB.Model(&models.OrderStatusHistory{}).
		Joins("JOIN orders ON order_status_history.order_id = orders.id").
		Where("orders.user_id = ? AND notify_user = ? AND order_status_history.created_at > ?",
			userID, true, time.Now().Add(-24*time.Hour)).
		Count(&count)

	c.JSON(http.StatusOK, gin.H{"unread_count": count})
}

func (n *NotificationController) CreateNotificationTemplate(c *gin.Context) {
	var req struct {
		Type      string `json:"type" binding:"required"`
		Title     string `json:"title" binding:"required"`
		Content   string `json:"content" binding:"required"`
		IsDefault bool   `json:"is_default"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// In a real implementation, you would have a notification_templates table
	// For now, we'll just return success
	c.JSON(http.StatusCreated, gin.H{
		"message": "Đã tạo mẫu thông báo thành công",
		"template": map[string]interface{}{
			"type":       req.Type,
			"title":      req.Title,
			"content":    req.Content,
			"is_default": req.IsDefault,
		},
	})
}

func (n *NotificationController) GetNotificationTemplates(c *gin.Context) {
	notificationType := c.Query("type")

	// Mock notification templates
	templates := []map[string]interface{}{
		{
			"id":         1,
			"type":       "order_created",
			"title":      "Đơn hàng mới",
			"content":    "Đơn hàng #{order_number} đã được tạo thành công.",
			"is_default": true,
		},
		{
			"id":         2,
			"type":       "order_paid",
			"title":      "Thanh toán thành công",
			"content":    "Đơn hàng #{order_number} đã được thanh toán thành công.",
			"is_default": true,
		},
		{
			"id":         3,
			"type":       "order_shipping",
			"title":      "Đang giao hàng",
			"content":    "Đơn hàng #{order_number} đang được giao. Mã vận đơn: {tracking_number}",
			"is_default": true,
		},
		{
			"id":         4,
			"type":       "order_completed",
			"title":      "Giao hàng thành công",
			"content":    "Đơn hàng #{order_number} đã được giao thành công.",
			"is_default": true,
		},
		{
			"id":         5,
			"type":       "order_canceled",
			"title":      "Đơn hàng đã hủy",
			"content":    "Đơn hàng #{order_number} đã bị hủy. Lý do: {reason}",
			"is_default": true,
		},
	}

	if notificationType != "" {
		var filteredTemplates []map[string]interface{}
		for _, template := range templates {
			if template["type"] == notificationType {
				filteredTemplates = append(filteredTemplates, template)
			}
		}
		templates = filteredTemplates
	}

	c.JSON(http.StatusOK, gin.H{"templates": templates})
}

func (n *NotificationController) SendBulkNotification(c *gin.Context) {
	var req struct {
		UserIDs []uint `json:"user_ids" binding:"required"`
		Title   string `json:"title" binding:"required"`
		Message string `json:"message" binding:"required"`
		Channel string `json:"channel" binding:"required,oneof=email sms websocket"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var successCount int
	var failedCount int

	for _, userID := range req.UserIDs {
		var user models.User
		if err := config.DB.First(&user, userID).Error; err != nil {
			failedCount++
			continue
		}

		// Create a mock order for notification
		mockOrder := models.Order{
			UserID: userID,
			User:   user,
		}

		var success bool
		var err error

		switch req.Channel {
		case "email":
			success, err = n.sendEmailNotification(mockOrder, "bulk_notification", req.Message)
		case "sms":
			success, err = n.sendSMSNotification(mockOrder, "bulk_notification", req.Message)
		case "websocket":
			success, err = n.sendWebSocketNotification(mockOrder, "bulk_notification", req.Message)
		}

		if err != nil || !success {
			failedCount++
		} else {
			successCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Đã gửi thông báo hàng loạt",
		"success_count": successCount,
		"failed_count":  failedCount,
		"total_count":   len(req.UserIDs),
	})
}

func (n *NotificationController) GetNotificationSettings(c *gin.Context) {
	// Mock notification settings
	settings := map[string]interface{}{
		"email_notifications": map[string]interface{}{
			"order_created":   true,
			"order_paid":      true,
			"order_shipping":  true,
			"order_completed": true,
			"order_canceled":  true,
			"promotions":      false,
		},
		"sms_notifications": map[string]interface{}{
			"order_created":   false,
			"order_paid":      false,
			"order_shipping":  true,
			"order_completed": false,
			"order_canceled":  true,
			"promotions":      false,
		},
		"websocket_notifications": map[string]interface{}{
			"order_created":   true,
			"order_paid":      true,
			"order_shipping":  true,
			"order_completed": true,
			"order_canceled":  true,
			"promotions":      false,
		},
	}

	c.JSON(http.StatusOK, gin.H{"settings": settings})
}

func (n *NotificationController) UpdateNotificationSettings(c *gin.Context) {
	var req struct {
		EmailNotifications     map[string]bool `json:"email_notifications"`
		SMSNotifications       map[string]bool `json:"sms_notifications"`
		WebSocketNotifications map[string]bool `json:"websocket_notifications"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// In a real implementation, you would save these settings to database
	// For now, we'll just return success
	c.JSON(http.StatusOK, gin.H{"message": "Đã cập nhật cài đặt thông báo"})
}
