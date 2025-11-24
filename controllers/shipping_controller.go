package controllers

import (
	"net/http"
	"strconv"
	"time"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type ShippingController struct{}

// GHN API response structures
type GHNProvince struct {
	ProvinceID   int    `json:"ProvinceID"`
	ProvinceName string `json:"ProvinceName"`
}

type GHNDistrict struct {
	DistrictID   int    `json:"DistrictID"`
	DistrictName string `json:"DistrictName"`
	ProvinceID   int    `json:"ProvinceID"`
}

type GHNWard struct {
	WardID     int    `json:"WardID"`
	WardName   string `json:"WardName"`
	DistrictID int    `json:"DistrictID"`
}

type GHNShippingFee struct {
	ServiceID   int     `json:"service_id"`
	ServiceName string  `json:"service_name"`
	Price       float64 `json:"price"`
}

// GHTK API response structures
type GHTKProvince struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type GHTKDistrict struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	ProvinceID int    `json:"province_id"`
}

type GHTKShippingFee struct {
	Fee      float64 `json:"fee"`
	Delivery string  `json:"delivery"`
}

func (ship *ShippingController) GetProvinces(c *gin.Context) {
	provider := c.DefaultQuery("provider", "ghn")

	switch provider {
	case "ghn":
		provinces, err := ship.getGHNProvinces()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lấy danh sách tỉnh/thành phố"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"provinces": provinces})
	case "ghtk":
		provinces, err := ship.getGHTKProvinces()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lấy danh sách tỉnh/thành phố"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"provinces": provinces})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nhà cung cấp không hợp lệ"})
	}
}

func (ship *ShippingController) GetDistricts(c *gin.Context) {
	provider := c.DefaultQuery("provider", "ghn")
	provinceID, err := strconv.Atoi(c.Query("province_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tỉnh/thành phố không hợp lệ"})
		return
	}

	switch provider {
	case "ghn":
		districts, err := ship.getGHNDistricts(provinceID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lấy danh sách quận/huyện"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"districts": districts})
	case "ghtk":
		districts, err := ship.getGHTKDistricts(provinceID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lấy danh sách quận/huyện"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"districts": districts})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nhà cung cấp không hợp lệ"})
	}
}

func (ship *ShippingController) GetWards(c *gin.Context) {
	provider := c.DefaultQuery("provider", "ghn")
	districtID, err := strconv.Atoi(c.Query("district_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID quận/huyện không hợp lệ"})
		return
	}

	switch provider {
	case "ghn":
		wards, err := ship.getGHNWards(districtID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể lấy danh sách phường/xã"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"wards": wards})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nhà cung cấp không hợp lệ"})
	}
}

func (ship *ShippingController) CalculateShippingFee(c *gin.Context) {
	var req struct {
		Provider   string  `json:"provider" binding:"required"`
		ProvinceID int     `json:"province_id" binding:"required"`
		DistrictID int     `json:"district_id" binding:"required"`
		WardID     int     `json:"ward_id"`
		Address    string  `json:"address" binding:"required"`
		Weight     float64 `json:"weight" binding:"required"`
		Value      float64 `json:"value"` // Order value for insurance
		Length     float64 `json:"length"`
		Width      float64 `json:"width"`
		Height     float64 `json:"height"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Weight <= 0 {
		req.Weight = 0.5 // Default weight 500g
	}

	switch req.Provider {
	case "ghn":
		fees, err := ship.calculateGHNFee(req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tính phí vận chuyển"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"fees": fees})
	case "ghtk":
		fee, err := ship.calculateGHTKFee(req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tính phí vận chuyển"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"fees": []GHTKShippingFee{fee}})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nhà cung cấp không hợp lệ"})
	}
}

func (ship *ShippingController) GetShippingMethods(c *gin.Context) {
	var methods []models.ShippingMethod
	config.DB.Where("is_active = ?", true).Find(&methods)
	c.JSON(http.StatusOK, gin.H{"methods": methods})
}

func (ship *ShippingController) CalculateInternalShipping(c *gin.Context) {
	var req struct {
		MethodCode string  `json:"method_code" binding:"required"`
		Weight     float64 `json:"weight"`
		Subtotal   float64 `json:"subtotal"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var method models.ShippingMethod
	if err := config.DB.Where("code = ? AND is_active = ?", req.MethodCode, true).First(&method).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Phương thức vận chuyển không tồn tại"})
		return
	}

	fee := method.BaseFee

	// Add weight-based fee
	if req.Weight > 0 && method.WeightFee > 0 {
		// Convert kg to appropriate unit (assuming weight is in kg)
		weightFee := req.Weight * method.WeightFee
		fee += weightFee
	}

	// Check for free shipping threshold
	if method.FreeThreshold > 0 && req.Subtotal >= method.FreeThreshold {
		fee = 0
	}

	// Calculate estimated delivery
	estimatedDays := method.EstimatedDays
	if estimatedDays > 0 {
		deliveryDate := time.Now().AddDate(0, 0, estimatedDays)
		c.JSON(http.StatusOK, gin.H{
			"fee":                fee,
			"method":             method,
			"estimated_delivery": deliveryDate.Format("2006-01-02"),
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"fee":    fee,
			"method": method,
		})
	}
}

// GHN API functions
func (ship *ShippingController) getGHNProvinces() ([]GHNProvince, error) {
	// Mock data - replace with actual GHN API call
	provinces := []GHNProvince{
		{ProvinceID: 201, ProvinceName: "Hà Nội"},
		{ProvinceID: 202, ProvinceName: "TP. Hồ Chí Minh"},
		{ProvinceID: 203, ProvinceName: "Đà Nẵng"},
	}
	return provinces, nil
}

func (ship *ShippingController) getGHNDistricts(provinceID int) ([]GHNDistrict, error) {
	// Mock data - replace with actual GHN API call
	districts := []GHNDistrict{
		{DistrictID: 1001, DistrictName: "Quận Ba Đình", ProvinceID: provinceID},
		{DistrictID: 1002, DistrictName: "Quận Hoàn Kiếm", ProvinceID: provinceID},
	}
	return districts, nil
}

func (ship *ShippingController) getGHNWards(districtID int) ([]GHNWard, error) {
	// Mock data - replace with actual GHN API call
	wards := []GHNWard{
		{WardID: 10001, WardName: "Phường Phúc Xá", DistrictID: districtID},
		{WardID: 10002, WardName: "Phường Trúc Bạch", DistrictID: districtID},
	}
	return wards, nil
}

func (ship *ShippingController) calculateGHNFee(req struct {
	Provider   string  `json:"provider" binding:"required"`
	ProvinceID int     `json:"province_id" binding:"required"`
	DistrictID int     `json:"district_id" binding:"required"`
	WardID     int     `json:"ward_id"`
	Address    string  `json:"address" binding:"required"`
	Weight     float64 `json:"weight" binding:"required"`
	Value      float64 `json:"value"`
	Length     float64 `json:"length"`
	Width      float64 `json:"width"`
	Height     float64 `json:"height"`
}) ([]GHNShippingFee, error) {
	// Mock calculation - replace with actual GHN API call
	baseFee := 30000.0

	// Adjust based on distance (mock calculation)
	if req.ProvinceID == 201 || req.ProvinceID == 202 { // Hanoi or HCMC
		baseFee = 25000.0
	} else {
		baseFee = 35000.0
	}

	// Add weight fee
	if req.Weight > 1.0 {
		baseFee += (req.Weight - 1.0) * 5000.0
	}

	fees := []GHNShippingFee{
		{
			ServiceID:   53321,
			ServiceName: "Giao hàng nhanh",
			Price:       baseFee + 10000.0,
		},
		{
			ServiceID:   53320,
			ServiceName: "Giao hàng tiêu chuẩn",
			Price:       baseFee,
		},
	}

	return fees, nil
}

// GHTK API functions
func (ship *ShippingController) getGHTKProvinces() ([]GHTKProvince, error) {
	// Mock data - replace with actual GHTK API call
	provinces := []GHTKProvince{
		{ID: 1, Name: "Hà Nội"},
		{ID: 2, Name: "TP. Hồ Chí Minh"},
		{ID: 3, Name: "Đà Nẵng"},
	}
	return provinces, nil
}

func (ship *ShippingController) getGHTKDistricts(provinceID int) ([]GHTKDistrict, error) {
	// Mock data - replace with actual GHTK API call
	districts := []GHTKDistrict{
		{ID: 1001, Name: "Quận Ba Đình", ProvinceID: provinceID},
		{ID: 1002, Name: "Quận Hoàn Kiếm", ProvinceID: provinceID},
	}
	return districts, nil
}

func (ship *ShippingController) calculateGHTKFee(req struct {
	Provider   string  `json:"provider" binding:"required"`
	ProvinceID int     `json:"province_id" binding:"required"`
	DistrictID int     `json:"district_id" binding:"required"`
	WardID     int     `json:"ward_id"`
	Address    string  `json:"address" binding:"required"`
	Weight     float64 `json:"weight" binding:"required"`
	Value      float64 `json:"value"`
	Length     float64 `json:"length"`
	Width      float64 `json:"width"`
	Height     float64 `json:"height"`
}) (GHTKShippingFee, error) {
	// Mock calculation - replace with actual GHTK API call
	baseFee := 25000.0

	// Adjust based on distance
	if req.ProvinceID == 1 || req.ProvinceID == 2 { // Hanoi or HCMC
		baseFee = 20000.0
	} else {
		baseFee = 30000.0
	}

	// Add weight fee
	if req.Weight > 0.5 {
		baseFee += float64(int((req.Weight-0.5)/0.5)) * 3000
	}

	// Add insurance fee for high-value orders
	if req.Value > 1000000 {
		baseFee += req.Value * 0.005 // 0.5% insurance
	}

	return GHTKShippingFee{
		Fee:      baseFee,
		Delivery: "Trong 2-4 ngày",
	}, nil
}

// Helper function to make HTTP requests to external APIs
func makeAPIRequest(url string, headers map[string]string, body interface{}) ([]byte, error) {
	// This would be implemented with an HTTP client
	// For now, return mock data
	return []byte{}, nil
}
