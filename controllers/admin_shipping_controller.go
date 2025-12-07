package controllers

import (
	"html/template"
	"net/http"
	"strconv"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type AdminShippingController struct{}

// Index - List all shipping methods
func (s *AdminShippingController) Index(c *gin.Context) {
	var shippingMethods []models.ShippingMethod
	config.DB.Order("is_active DESC, name ASC").Find(&shippingMethods)

	user, _ := c.Get("user")

	tmpl, err := template.ParseFiles(
		"templates/admin/base.html",
		"templates/admin/shipping/index.html",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error loading template: " + err.Error()})
		return
	}

	c.Status(http.StatusOK)
	err = tmpl.ExecuteTemplate(c.Writer, "admin-base", gin.H{
		"title":           "Quản lý phương thức vận chuyển",
		"user":            user,
		"currentPage":     "shipping",
		"shippingMethods": shippingMethods,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error executing template: " + err.Error()})
	}
}

// New - Show create form
func (s *AdminShippingController) New(c *gin.Context) {
	user, _ := c.Get("user")

	tmpl, err := template.ParseFiles(
		"templates/admin/base.html",
		"templates/admin/shipping/form.html",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error loading template: " + err.Error()})
		return
	}

	c.Status(http.StatusOK)
	tmpl.ExecuteTemplate(c.Writer, "admin-base", gin.H{
		"title":       "Thêm phương thức vận chuyển",
		"user":        user,
		"currentPage": "shipping",
		"action":      "/admin/shipping",
		"method":      "POST",
	})
}

// Create - Create new shipping method
func (s *AdminShippingController) Create(c *gin.Context) {
	var req struct {
		Name          string  `form:"name" binding:"required"`
		Code          string  `form:"code" binding:"required"`
		Description   string  `form:"description"`
		BaseFee       float64 `form:"base_fee" binding:"required"`
		WeightFee     float64 `form:"weight_fee"`
		FreeThreshold float64 `form:"free_threshold"`
		EstimatedDays int     `form:"estimated_days"`
		IsActive      bool    `form:"is_active"`
	}

	if err := c.ShouldBind(&req); err != nil {
		user, _ := c.Get("user")
		c.HTML(http.StatusBadRequest, "admin/shipping/form.html", gin.H{
			"title":  "Thêm phương thức vận chuyển",
			"user":   user,
			"error":  "Dữ liệu không hợp lệ: " + err.Error(),
			"action": "/admin/shipping",
			"method": "POST",
			"data":   req,
		})
		return
	}

	// Check if code already exists
	var existing models.ShippingMethod
	if config.DB.Where("code = ?", req.Code).First(&existing).Error == nil {
		user, _ := c.Get("user")
		c.HTML(http.StatusBadRequest, "admin/shipping/form.html", gin.H{
			"title":  "Thêm phương thức vận chuyển",
			"user":   user,
			"error":  "Mã phương thức đã tồn tại",
			"action": "/admin/shipping",
			"method": "POST",
			"data":   req,
		})
		return
	}

	shippingMethod := models.ShippingMethod{
		Name:          req.Name,
		Code:          req.Code,
		Description:   req.Description,
		BaseFee:       req.BaseFee,
		WeightFee:     req.WeightFee,
		FreeThreshold: req.FreeThreshold,
		EstimatedDays: req.EstimatedDays,
		IsActive:      req.IsActive,
	}

	if err := config.DB.Create(&shippingMethod).Error; err != nil {
		user, _ := c.Get("user")
		c.HTML(http.StatusInternalServerError, "admin/shipping/form.html", gin.H{
			"title":  "Thêm phương thức vận chuyển",
			"user":   user,
			"error":  "Không thể tạo phương thức vận chuyển",
			"action": "/admin/shipping",
			"method": "POST",
			"data":   req,
		})
		return
	}

	c.Redirect(http.StatusFound, "/admin/shipping")
}

// Edit - Show edit form
func (s *AdminShippingController) Edit(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.Redirect(http.StatusFound, "/admin/shipping")
		return
	}

	var shippingMethod models.ShippingMethod
	if err := config.DB.First(&shippingMethod, id).Error; err != nil {
		c.Redirect(http.StatusFound, "/admin/shipping")
		return
	}

	user, _ := c.Get("user")

	tmpl, err := template.ParseFiles(
		"templates/admin/base.html",
		"templates/admin/shipping/form.html",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error loading template: " + err.Error()})
		return
	}

	c.Status(http.StatusOK)
	tmpl.ExecuteTemplate(c.Writer, "admin-base", gin.H{
		"title":          "Chỉnh sửa phương thức vận chuyển",
		"user":           user,
		"currentPage":    "shipping",
		"action":         "/admin/shipping/" + c.Param("id"),
		"method":         "PUT",
		"shippingMethod": shippingMethod,
	})
}

// Update - Update shipping method
func (s *AdminShippingController) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.Redirect(http.StatusFound, "/admin/shipping")
		return
	}

	var shippingMethod models.ShippingMethod
	if err := config.DB.First(&shippingMethod, id).Error; err != nil {
		c.Redirect(http.StatusFound, "/admin/shipping")
		return
	}

	var req struct {
		Name          string  `form:"name" binding:"required"`
		Code          string  `form:"code" binding:"required"`
		Description   string  `form:"description"`
		BaseFee       float64 `form:"base_fee" binding:"required"`
		WeightFee     float64 `form:"weight_fee"`
		FreeThreshold float64 `form:"free_threshold"`
		EstimatedDays int     `form:"estimated_days"`
		IsActive      bool    `form:"is_active"`
	}

	if err := c.ShouldBind(&req); err != nil {
		user, _ := c.Get("user")
		c.HTML(http.StatusBadRequest, "admin/shipping/form.html", gin.H{
			"title":          "Chỉnh sửa phương thức vận chuyển",
			"user":           user,
			"error":          "Dữ liệu không hợp lệ: " + err.Error(),
			"action":         "/admin/shipping/" + c.Param("id"),
			"method":         "PUT",
			"shippingMethod": shippingMethod,
		})
		return
	}

	// Check if code already exists (excluding current record)
	var existing models.ShippingMethod
	if config.DB.Where("code = ? AND id != ?", req.Code, id).First(&existing).Error == nil {
		user, _ := c.Get("user")
		c.HTML(http.StatusBadRequest, "admin/shipping/form.html", gin.H{
			"title":          "Chỉnh sửa phương thức vận chuyển",
			"user":           user,
			"error":          "Mã phương thức đã tồn tại",
			"action":         "/admin/shipping/" + c.Param("id"),
			"method":         "PUT",
			"shippingMethod": shippingMethod,
		})
		return
	}

	shippingMethod.Name = req.Name
	shippingMethod.Code = req.Code
	shippingMethod.Description = req.Description
	shippingMethod.BaseFee = req.BaseFee
	shippingMethod.WeightFee = req.WeightFee
	shippingMethod.FreeThreshold = req.FreeThreshold
	shippingMethod.EstimatedDays = req.EstimatedDays
	shippingMethod.IsActive = req.IsActive

	if err := config.DB.Save(&shippingMethod).Error; err != nil {
		user, _ := c.Get("user")
		c.HTML(http.StatusInternalServerError, "admin/shipping/form.html", gin.H{
			"title":          "Chỉnh sửa phương thức vận chuyển",
			"user":           user,
			"error":          "Không thể cập nhật phương thức vận chuyển",
			"action":         "/admin/shipping/" + c.Param("id"),
			"method":         "PUT",
			"shippingMethod": shippingMethod,
		})
		return
	}

	c.Redirect(http.StatusFound, "/admin/shipping")
}

// Delete - Delete shipping method
func (s *AdminShippingController) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID không hợp lệ"})
		return
	}

	var shippingMethod models.ShippingMethod
	if err := config.DB.First(&shippingMethod, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy phương thức vận chuyển"})
		return
	}

	// Check if shipping method is being used
	var orderCount int64
	config.DB.Model(&models.Order{}).Where("shipping_method_id = ?", id).Count(&orderCount)
	if orderCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Không thể xóa phương thức vận chuyển đang được sử dụng trong đơn hàng",
		})
		return
	}

	if err := config.DB.Delete(&shippingMethod).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể xóa phương thức vận chuyển"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Đã xóa phương thức vận chuyển"})
}

// ToggleActive - Toggle active status
func (s *AdminShippingController) ToggleActive(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID không hợp lệ"})
		return
	}

	var shippingMethod models.ShippingMethod
	if err := config.DB.First(&shippingMethod, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy phương thức vận chuyển"})
		return
	}

	shippingMethod.IsActive = !shippingMethod.IsActive
	if err := config.DB.Save(&shippingMethod).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể cập nhật trạng thái"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "Đã cập nhật trạng thái",
		"is_active": shippingMethod.IsActive,
	})
}
