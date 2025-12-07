package models

import (
	"time"

	"gorm.io/gorm"
)

type Order struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at"`

	UserID        uint   `gorm:"not null" json:"user_id"`
	OrderNumber   string `gorm:"uniqueIndex;size:50" json:"order_number"`
	Status        string `gorm:"default:pending" json:"status"`
	PaymentStatus string `gorm:"default:pending" json:"payment_status"`

	// Pricing
	Subtotal       float64 `gorm:"not null" json:"subtotal"`
	TaxAmount      float64 `gorm:"default:0" json:"tax_amount"`
	ShippingFee    float64 `gorm:"default:0" json:"shipping_fee"`
	DiscountAmount float64 `gorm:"default:0" json:"discount_amount"`
	TotalAmount    float64 `gorm:"not null" json:"total_amount"`

	// Shipping
	ShippingMethodID   *uint          `json:"shipping_method_id"`
	ShippingMethod     ShippingMethod `gorm:"foreignKey:ShippingMethodID" json:"shipping_method"`
	ShippingFirstName  string         `gorm:"size:50" json:"shipping_first_name"`
	ShippingLastName   string         `gorm:"size:50" json:"shipping_last_name"`
	ShippingPhone      string         `gorm:"size:20" json:"shipping_phone"`
	ShippingAddress    string         `gorm:"size:255" json:"shipping_address"`
	ShippingCity       string         `gorm:"size:100" json:"shipping_city"`
	ShippingDistrict   string         `gorm:"size:100" json:"shipping_district"`
	ShippingWard       string         `gorm:"size:100" json:"shipping_ward"`
	ShippingPostalCode string         `gorm:"size:20" json:"shipping_postal_code"`
	ShippingCountry    string         `gorm:"default:Vietnam" json:"shipping_country"`
	EstimatedDelivery  *time.Time     `json:"estimated_delivery"`

	// Payment
	PaymentMethod  string `gorm:"size:50" json:"payment_method"`
	TrackingNumber string `gorm:"size:100" json:"tracking_number"`

	// Notes
	CustomerNotes string `gorm:"type:text" json:"customer_notes"`
	AdminNotes    string `gorm:"type:text" json:"admin_notes"`

	// Events
	PaidAt      *time.Time `json:"paid_at"`
	ShippedAt   *time.Time `json:"shipped_at"`
	DeliveredAt *time.Time `json:"delivered_at"`
	CanceledAt  *time.Time `json:"canceled_at"`

	// Relations
	User          User                 `gorm:"foreignKey:UserID" json:"user"`
	OrderItems    []OrderItem          `json:"order_items"`
	Payments      []Payment            `json:"payments"`
	Vouchers      []OrderVoucher       `json:"vouchers"`
	StatusHistory []OrderStatusHistory `json:"status_history"`
	StockLocks    []StockLock          `json:"stock_locks"`
}

type OrderItem struct {
	ID        uint    `gorm:"primarykey" json:"id"`
	OrderID   uint    `gorm:"not null" json:"order_id"`
	ProductID uint    `gorm:"not null" json:"product_id"`
	Quantity  int     `gorm:"not null" json:"quantity"`
	Price     float64 `gorm:"not null" json:"price"`

	// Relations
	Order   Order   `gorm:"foreignKey:OrderID" json:"order"`
	Product Product `gorm:"foreignKey:ProductID" json:"product"`
}
