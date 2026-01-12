package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // Soft delete support
	
	Email     string  `gorm:"uniqueIndex;not null" json:"email"` // Unique email
	Password  string  `gorm:"not null" json:"-"` // Password is hidden in JSON responses
	FirstName string  `gorm:"not null" json:"first_name"`
	LastName  string  `gorm:"not null" json:"last_name"`
	Role      string  `gorm:"default:'customer'" json:"role"` // 'customer' or 'admin'
	
	// Relationships: A user can have many orders
	Orders    []Order `gorm:"foreignKey:UserID" json:"orders,omitempty"`
}

// Product represents an item available for purchase
type Product struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	
	Name        string  `gorm:"not null" json:"name"`
	Description string  `gorm:"type:text" json:"description"`
	Price       float64 `gorm:"not null" json:"price"`
	Stock       int     `gorm:"not null;default:0" json:"stock"` // Available quantity
	Category    string  `json:"category"`
	ImageURL    string  `json:"image_url"`
	SKU         string  `gorm:"uniqueIndex" json:"sku"` // Stock Keeping Unit
	
	// Relationships: A product can be in many order items
	OrderItems  []OrderItem `gorm:"foreignKey:ProductID" json:"-"`
}

// Order represents a customer's purchase
type Order struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	
	UserID      uint    `gorm:"not null" json:"user_id"` // Foreign key to User
	TotalAmount float64 `gorm:"not null" json:"total_amount"`
	Status      string  `gorm:"default:'pending'" json:"status"` // pending, processing, shipped, delivered, cancelled
	
	// Shipping Information
	ShippingAddress string `gorm:"type:text" json:"shipping_address"`
	PaymentMethod   string `json:"payment_method"`
	TrackingNumber  string `json:"tracking_number,omitempty"`
	
	// Relationships
	User       User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
	OrderItems []OrderItem `gorm:"foreignKey:OrderID" json:"order_items,omitempty"`
}

// OrderItem represents individual products within an order
type OrderItem struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	
	OrderID   uint    `gorm:"not null" json:"order_id"`   // Foreign key to Order
	ProductID uint    `gorm:"not null" json:"product_id"` // Foreign key to Product
	Quantity  int     `gorm:"not null" json:"quantity"`
	Price     float64 `gorm:"not null" json:"price"` // Price at time of purchase
	
	// Relationships
	Order   Order   `gorm:"foreignKey:OrderID" json:"-"`
	Product Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

// TableName methods explicitly define table names (optional but good practice)
func (User) TableName() string {
	return "users"
}

func (Product) TableName() string {
	return "products"
}

func (Order) TableName() string {
	return "orders"
}

func (OrderItem) TableName() string {
	return "order_items"
}