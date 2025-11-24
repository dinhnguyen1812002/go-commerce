package models

import (
	"time"

	"gorm.io/gorm"
)

type Address struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`

	UserID     uint   `gorm:"not null" json:"user_id"`
	Type       string `gorm:"default:shipping" json:"type"` // shipping, billing
	FirstName  string `gorm:"size:50;not null" json:"first_name"`
	LastName   string `gorm:"size:50;not null" json:"last_name"`
	Phone      string `gorm:"size:20;not null" json:"phone"`
	Address    string `gorm:"size:255;not null" json:"address"`
	City       string `gorm:"size:100;not null" json:"city"`
	District   string `gorm:"size:100;not null" json:"district"`
	Ward       string `gorm:"size:100" json:"ward"`
	PostalCode string `gorm:"size:20" json:"postal_code"`
	Country    string `gorm:"default:Vietnam" json:"country"`
	IsDefault  bool   `gorm:"default:false" json:"is_default"`

	// Relations
	User User `gorm:"foreignKey:UserID" json:"user"`
}

type Voucher struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`

	Code        string    `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Name        string    `gorm:"size:255;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Type        string    `gorm:"not null" json:"type"` // percentage, fixed
	Value       float64   `gorm:"not null" json:"value"`
	MinAmount   float64   `json:"min_amount"`                   // Minimum order amount
	MaxDiscount float64   `json:"max_discount"`                 // Maximum discount amount
	UsageLimit  int       `json:"usage_limit"`                  // Total usage limit
	UsageCount  int       `gorm:"default:0" json:"usage_count"` // Current usage count
	UserLimit   int       `json:"user_limit"`                   // Limit per user
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`

	// Relations
	OrderVouchers []OrderVoucher `json:"order_vouchers"`
}

type OrderVoucher struct {
	ID        uint    `gorm:"primarykey" json:"id"`
	OrderID   uint    `gorm:"not null" json:"order_id"`
	VoucherID uint    `gorm:"not null" json:"voucher_id"`
	Discount  float64 `gorm:"not null" json:"discount"`

	// Relations
	Order   Order   `gorm:"foreignKey:OrderID" json:"order"`
	Voucher Voucher `gorm:"foreignKey:VoucherID" json:"voucher"`
}

type Payment struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`

	OrderID       uint       `gorm:"not null" json:"order_id"`
	Method        string     `gorm:"not null" json:"method"`        // cod, vnpay, momo, zalopay, paypal, stripe
	Status        string     `gorm:"default:pending" json:"status"` // pending, success, failed, canceled, refunded
	Amount        float64    `gorm:"not null" json:"amount"`
	TransactionID string     `gorm:"size:255" json:"transaction_id"`
	GatewayData   string     `gorm:"type:json" json:"gateway_data"` // Store gateway response
	FailedReason  string     `gorm:"type:text" json:"failed_reason"`
	ProcessedAt   *time.Time `json:"processed_at"`

	// Relations
	Order Order `gorm:"foreignKey:OrderID" json:"order"`
}

type ShippingMethod struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`

	Name          string  `gorm:"size:100;not null" json:"name"`
	Code          string  `gorm:"uniqueIndex;size:50;not null" json:"code"`
	Description   string  `gorm:"type:text" json:"description"`
	BaseFee       float64 `gorm:"not null" json:"base_fee"`
	WeightFee     float64 `gorm:"default:0" json:"weight_fee"` // Fee per kg
	FreeThreshold float64 `json:"free_threshold"`              // Free shipping threshold
	EstimatedDays int     `json:"estimated_days"`              // Estimated delivery days
	IsActive      bool    `gorm:"default:true" json:"is_active"`

	// Relations
	Orders []Order `json:"orders"`
}

type OrderStatusHistory struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`

	OrderID    uint   `gorm:"not null" json:"order_id"`
	Status     string `gorm:"not null" json:"status"`
	Comment    string `gorm:"type:text" json:"comment"`
	NotifyUser bool   `gorm:"default:true" json:"notify_user"`
	CreatedBy  uint   `json:"created_by"` // Admin user ID

	// Relations
	Order Order `gorm:"foreignKey:OrderID" json:"order"`
}

type StockLock struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`

	OrderID   uint      `gorm:"not null" json:"order_id"`
	ProductID uint      `gorm:"not null" json:"product_id"`
	Quantity  int       `gorm:"not null" json:"quantity"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`

	// Relations
	Order   Order   `gorm:"foreignKey:OrderID" json:"order"`
	Product Product `gorm:"foreignKey:ProductID" json:"product"`
}
