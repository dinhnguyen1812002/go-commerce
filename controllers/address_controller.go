package controllers

import (
	"net/http"
	"strconv"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type AddressController struct{}

func (ac *AddressController) GetAddresses(c *gin.Context) {
	userID := c.GetUint("userID")

	var addresses []models.Address
	config.DB.Where("user_id = ?", userID).Order("is_default DESC, created_at DESC").Find(&addresses)

	c.JSON(http.StatusOK, gin.H{"addresses": addresses})
}

func (ac *AddressController) CreateAddress(c *gin.Context) {
	userID := c.GetUint("userID")

	var req struct {
		Type       string `json:"type" binding:"required,oneof=shipping billing"`
		FirstName  string `json:"first_name" binding:"required"`
		LastName   string `json:"last_name" binding:"required"`
		Phone      string `json:"phone" binding:"required"`
		Address    string `json:"address" binding:"required"`
		City       string `json:"city" binding:"required"`
		District   string `json:"district" binding:"required"`
		Ward       string `json:"ward"`
		PostalCode string `json:"postal_code"`
		Country    string `json:"country"`
		IsDefault  bool   `json:"is_default"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// If setting as default, unset other default addresses of same type
	if req.IsDefault {
		config.DB.Model(&models.Address{}).Where("user_id = ? AND type = ?", userID, req.Type).Update("is_default", false)
	}

	address := models.Address{
		UserID:     userID,
		Type:       req.Type,
		FirstName:  req.FirstName,
		LastName:   req.LastName,
		Phone:      req.Phone,
		Address:    req.Address,
		City:       req.City,
		District:   req.District,
		Ward:       req.Ward,
		PostalCode: req.PostalCode,
		Country:    req.Country,
		IsDefault:  req.IsDefault,
	}

	if address.Country == "" {
		address.Country = "Vietnam"
	}

	if err := config.DB.Create(&address).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tạo địa chỉ"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Đã tạo địa chỉ thành công",
		"address": address,
	})
}

func (addr *AddressController) Update(c *gin.Context) {
	userID := c.GetUint("userID")

	addressID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID không hợp lệ"})
		return
	}

	var address models.Address
	if err := config.DB.Where("id = ? AND user_id = ?", addressID, userID).First(&address).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy địa chỉ"})
		return
	}

	var req struct {
		FirstName  string `json:"first_name" binding:"required"`
		LastName   string `json:"last_name" binding:"required"`
		Phone      string `json:"phone" binding:"required"`
		Address    string `json:"address" binding:"required"`
		City       string `json:"city" binding:"required"`
		District   string `json:"district" binding:"required"`
		Ward       string `json:"ward"`
		PostalCode string `json:"postal_code"`
		Country    string `json:"country"`
		IsDefault  bool   `json:"is_default"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// If setting as default, unset other default addresses of same type
	if req.IsDefault && !address.IsDefault {
		config.DB.Model(&models.Address{}).Where("user_id = ? AND type = ? AND id != ?", userID, address.Type, addressID).Update("is_default", false)
	}

	address.FirstName = req.FirstName
	address.LastName = req.LastName
	address.Phone = req.Phone
	address.Address = req.Address
	address.City = req.City
	address.District = req.District
	address.Ward = req.Ward
	address.PostalCode = req.PostalCode
	address.Country = req.Country
	if req.Country == "" {
		address.Country = "Vietnam"
	}
	address.IsDefault = req.IsDefault

	if err := config.DB.Save(&address).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật địa chỉ"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Đã cập nhật địa chỉ thành công",
		"address": address,
	})
}

func (addr *AddressController) Delete(c *gin.Context) {
	userID := c.GetUint("userID")

	addressID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID không hợp lệ"})
		return
	}

	var address models.Address
	if err := config.DB.Where("id = ? AND user_id = ?", addressID, userID).First(&address).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy địa chỉ"})
		return
	}

	if err := config.DB.Delete(&address).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể xóa địa chỉ"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã xóa địa chỉ thành công"})
}

func (addr *AddressController) SetDefault(c *gin.Context) {
	userID := c.GetUint("userID")

	addressID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID không hợp lệ"})
		return
	}

	var address models.Address
	if err := config.DB.Where("id = ? AND user_id = ?", addressID, userID).First(&address).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy địa chỉ"})
		return
	}

	// Unset other default addresses of same type
	config.DB.Model(&models.Address{}).Where("user_id = ? AND type = ?", userID, address.Type).Update("is_default", false)

	// Set this address as default
	address.IsDefault = true
	if err := config.DB.Save(&address).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể đặt làm địa chỉ mặc định"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Đã đặt làm địa chỉ mặc định",
		"address": address,
	})
}

func (addr *AddressController) GetDefault(c *gin.Context) {
	userID := c.GetUint("userID")
	addressType := c.DefaultQuery("type", "shipping")

	var address models.Address
	if err := config.DB.Where("user_id = ? AND type = ? AND is_default = ?", userID, addressType, true).First(&address).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy địa chỉ mặc định"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"address": address})
}

func (ac *AddressController) GetAddress(c *gin.Context) {
	userID := c.GetUint("userID")

	addressID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID không hợp lệ"})
		return
	}

	var address models.Address
	if err := config.DB.Where("id = ? AND user_id = ?", addressID, userID).First(&address).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy địa chỉ"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"address": address})
}

func (ac *AddressController) UpdateAddress(c *gin.Context) {
	userID := c.GetUint("userID")
	addressID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID địa chỉ không hợp lệ"})
		return
	}

	var address models.Address
	if err := config.DB.Where("id = ? AND user_id = ?", addressID, userID).First(&address).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Địa chỉ không tồn tại"})
		return
	}

	var req struct {
		Type       string `json:"type" binding:"required,oneof=shipping billing"`
		FirstName  string `json:"first_name" binding:"required"`
		LastName   string `json:"last_name" binding:"required"`
		Phone      string `json:"phone" binding:"required"`
		Address    string `json:"address" binding:"required"`
		City       string `json:"city" binding:"required"`
		District   string `json:"district" binding:"required"`
		Ward       string `json:"ward"`
		PostalCode string `json:"postal_code"`
		Country    string `json:"country"`
		IsDefault  bool   `json:"is_default"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// If setting as default, unset other default addresses
	if req.IsDefault && !address.IsDefault {
		config.DB.Model(&models.Address{}).Where("user_id = ? AND type = ? AND id != ?", userID, req.Type, addressID).Update("is_default", false)
	}

	address.Type = req.Type
	address.FirstName = req.FirstName
	address.LastName = req.LastName
	address.Phone = req.Phone
	address.Address = req.Address
	address.City = req.City
	address.District = req.District
	address.Ward = req.Ward
	address.PostalCode = req.PostalCode
	address.Country = req.Country
	address.IsDefault = req.IsDefault

	if err := config.DB.Save(&address).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật địa chỉ"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Đã cập nhật địa chỉ thành công",
		"address": address,
	})
}

func (ac *AddressController) DeleteAddress(c *gin.Context) {
	userID := c.GetUint("userID")
	addressID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID địa chỉ không hợp lệ"})
		return
	}

	var address models.Address
	if err := config.DB.Where("id = ? AND user_id = ?", addressID, userID).First(&address).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Địa chỉ không tồn tại"})
		return
	}

	if err := config.DB.Delete(&address).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể xóa địa chỉ"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã xóa địa chỉ thành công"})
}

func (ac *AddressController) SetDefaultAddress(c *gin.Context) {
	userID := c.GetUint("userID")
	addressID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID địa chỉ không hợp lệ"})
		return
	}

	var address models.Address
	if err := config.DB.Where("id = ? AND user_id = ?", addressID, userID).First(&address).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Địa chỉ không tồn tại"})
		return
	}

	// Unset other default addresses of same type
	config.DB.Model(&models.Address{}).Where("user_id = ? AND type = ? AND id != ?", userID, address.Type, addressID).Update("is_default", false)

	// Set this as default
	address.IsDefault = true
	config.DB.Save(&address)

	c.JSON(http.StatusOK, gin.H{
		"message": "Đã đặt làm địa chỉ mặc định",
		"address": address,
	})
}
