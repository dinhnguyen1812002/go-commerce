package controllers

import (
	"net/http"
	"strconv"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type UserController struct{}

func (u *UserController) Profile(c *gin.Context) {
	userID := c.GetUint("user_id")

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.HTML(http.StatusNotFound, "errors/404", gin.H{
			"title": "Không tìm thấy người dùng",
		})
		return
	}

	c.HTML(http.StatusOK, "user/profile", gin.H{
		"title": "Thông tin cá nhân",
		"user":  user,
	})
}

func (u *UserController) UpdateProfile(c *gin.Context) {
	userID := c.GetUint("user_id")

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy người dùng"})
		return
	}

	// Update fields
	user.FirstName = c.PostForm("first_name")
	user.LastName = c.PostForm("last_name")
	user.Phone = c.PostForm("phone")
	user.Address = c.PostForm("address")
	user.City = c.PostForm("city")
	user.District = c.PostForm("district")
	user.Ward = c.PostForm("ward")

	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật thông tin"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cập nhật thông tin thành công"})
}

func (u *UserController) ChangePassword(c *gin.Context) {
	userID := c.GetUint("user_id")
	currentPassword := c.PostForm("current_password")
	newPassword := c.PostForm("new_password")
	confirmPassword := c.PostForm("confirm_password")

	if newPassword != confirmPassword {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mật khẩu xác nhận không khớp"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy người dùng"})
		return
	}

	// Verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(currentPassword)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mật khẩu hiện tại không đúng"})
		return
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể mã hóa mật khẩu"})
		return
	}

	// Update password
	user.Password = string(hashedPassword)
	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật mật khẩu"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đổi mật khẩu thành công"})
}

func (u *UserController) OrderHistory(c *gin.Context) {
	userID := c.GetUint("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := 10
	offset := (page - 1) * limit

	var orders []models.Order
	var total int64

	db := config.DB.Where("user_id = ?", userID).
		Preload("OrderItems").
		Preload("OrderItems.Product").
		Preload("OrderItems.Product.Images")

	db.Model(&models.Order{}).Count(&total)
	db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&orders)

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	currentUserCtx, _ := c.Get("user")
	c.HTML(http.StatusOK, "user/orders", gin.H{
		"title":      "Lịch sử đơn hàng",
		"orders":     orders,
		"page":       page,
		"totalPages": totalPages,
		"total":      total,
		"user":       currentUserCtx,
	})
}

func (u *UserController) OrderDetail(c *gin.Context) {
	userID := c.GetUint("user_id")
	orderID := c.Param("id")

	var order models.Order
	result := config.DB.Where("id = ? AND user_id = ?", orderID, userID).
		Preload("OrderItems").
		Preload("OrderItems.Product").
		Preload("OrderItems.Product.Images").
		First(&order)

	if result.Error != nil {
		c.HTML(http.StatusNotFound, "errors/404", gin.H{
			"title": "Không tìm thấy đơn hàng",
		})
		return
	}

	currentUserCtx, _ := c.Get("user")
	c.HTML(http.StatusOK, "user/order_detail", gin.H{
		"title": "Chi tiết đơn hàng #" + order.OrderNumber,
		"order": order,
		"user":  currentUserCtx,
	})
}
