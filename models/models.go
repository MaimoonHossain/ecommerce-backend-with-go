package models

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// User represents a customer or admin in the system
// V2: Enhanced with profile and notification preferences
// GORM automatically creates a table named "users" from this struct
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
	
	// V2: Extended user profile
	Phone          string `json:"phone,omitempty"`
	DateOfBirth    *time.Time `json:"date_of_birth,omitempty"`
	Gender         string `json:"gender,omitempty"` // 'male', 'female', 'other'
	ProfileImage   string `json:"profile_image,omitempty"`
	
	// V2: Account status
	IsActive       bool       `gorm:"default:true" json:"is_active"`
	IsVerified     bool       `gorm:"default:false" json:"is_verified"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	
	// V2: Notification preferences
	NotifyEmail    bool `gorm:"default:true" json:"notify_email"`
	NotifySMS      bool `gorm:"default:false" json:"notify_sms"`
	NotifyPush     bool `gorm:"default:true" json:"notify_push"`
	MarketingEmails bool `gorm:"default:true" json:"marketing_emails"`
	
	// V2: Login tracking
	LastLoginAt    *time.Time `json:"last_login_at,omitempty"`
	LastLoginIP    string     `json:"last_login_ip,omitempty"`
	LoginCount     int        `gorm:"default:0" json:"login_count"`
	
	// V2: Account security
	PasswordChangedAt *time.Time `json:"password_changed_at,omitempty"`
	TwoFactorEnabled  bool       `gorm:"default:false" json:"two_factor_enabled"`
	
	// V1: Relationships (kept for compatibility)
	Orders    []Order `gorm:"foreignKey:UserID" json:"orders,omitempty"`
	
	// V2: New relationships
	Addresses     []UserAddress  `gorm:"foreignKey:UserID" json:"addresses,omitempty"`
	Cart          *Cart          `gorm:"foreignKey:UserID" json:"cart,omitempty"`
	Reviews       []Review       `gorm:"foreignKey:UserID" json:"reviews,omitempty"`
	Notifications []Notification `gorm:"foreignKey:UserID" json:"notifications,omitempty"`
	Wishlists     []Wishlist     `gorm:"foreignKey:UserID" json:"wishlists,omitempty"`
	AuditLogs     []AuditLog     `gorm:"foreignKey:UserID" json:"-"`
}

// Product represents an item available for purchase
// V2: Enhanced with brand, categories, and variants support
type Product struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	
	Name        string  `gorm:"not null" json:"name"`
	Slug        string  `gorm:"uniqueIndex" json:"slug,omitempty"` // V2: URL-friendly name
	Description string  `gorm:"type:text" json:"description"`
	Price       float64 `gorm:"not null" json:"price"` // V1: Base price (kept for compatibility)
	Stock       int     `gorm:"not null;default:0" json:"stock"` // V1: Total stock (kept for compatibility)
	Category    string  `json:"category"` // V1: Simple category (kept for compatibility)
	ImageURL    string  `json:"image_url"` // V1: Single image (kept for compatibility)
	SKU         string  `gorm:"uniqueIndex" json:"sku"` // V1: Simple SKU (kept for compatibility)
	
	// V2: New fields for enhanced functionality
	BrandID     *uint   `gorm:"index" json:"brand_id,omitempty"`
	Brand       *Brand  `gorm:"foreignKey:BrandID" json:"brand,omitempty"`
	
	// V2: Additional product details
	ShortDescription string  `json:"short_description,omitempty"`
	Images         datatypes.JSON `gorm:"type:jsonb" json:"images,omitempty"`
	VideoURL         string  `json:"video_url,omitempty"`
	
	// V2: Product specifications (stored as JSON for flexibility)
	Specifications datatypes.JSON `gorm:"type:jsonb" json:"specifications,omitempty"`
	
	// V2: Product status
	IsActive         bool    `gorm:"default:true" json:"is_active"`
	IsFeatured       bool    `gorm:"default:false" json:"is_featured"`
	IsOnSale         bool    `gorm:"default:false" json:"is_on_sale"`
	SalePrice        float64 `json:"sale_price,omitempty"`
	
	// V2: SEO & Marketing
	MetaTitle       string `json:"meta_title,omitempty"`
	MetaDescription string `json:"meta_description,omitempty"`
	MetaKeywords    string `json:"meta_keywords,omitempty"`
	
	// V2: Product metrics
	ViewCount       int     `gorm:"default:0" json:"view_count"`
	SalesCount      int     `gorm:"default:0" json:"sales_count"`
	AverageRating   float64 `gorm:"default:0" json:"average_rating"`
	ReviewCount     int     `gorm:"default:0" json:"review_count"`
	
	// V2: Shipping details
	Weight          float64 `json:"weight,omitempty"` // in kg
	Length          float64 `json:"length,omitempty"` // in cm
	Width           float64 `json:"width,omitempty"`
	Height          float64 `json:"height,omitempty"`
	RequiresShipping bool   `gorm:"default:true" json:"requires_shipping"`
	
	// V1: Relationships (kept for compatibility)
	OrderItems  []OrderItem `gorm:"foreignKey:ProductID" json:"-"`
	
	// V2: New relationships
	Categories []Category        `gorm:"many2many:product_categories;" json:"categories,omitempty"`
	Variants   []ProductVariant  `gorm:"foreignKey:ProductID" json:"variants,omitempty"`
	Reviews    []Review          `gorm:"foreignKey:ProductID" json:"reviews,omitempty"`
	Wishlists  []Wishlist        `gorm:"foreignKey:ProductID" json:"-"`
}

// Order represents a customer's purchase
// V2: Enhanced with payments, shipments, and status tracking
type Order struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	
	UserID      uint    `gorm:"not null" json:"user_id"` // Foreign key to User
	TotalAmount float64 `gorm:"not null" json:"total_amount"`
	Status      string  `gorm:"default:'pending'" json:"status"` // pending, processing, shipped, delivered, cancelled
	
	// V1: Shipping Information (kept for compatibility)
	ShippingAddress string `gorm:"type:text" json:"shipping_address"`
	PaymentMethod   string `json:"payment_method"`
	TrackingNumber  string `json:"tracking_number,omitempty"`
	
	// V2: Enhanced financial details
	SubTotal        float64 `json:"sub_total"`
	TaxAmount       float64 `json:"tax_amount,omitempty"`
	ShippingAmount  float64 `json:"shipping_amount,omitempty"`
	DiscountAmount  float64 `json:"discount_amount,omitempty"`
	
	// V2: Address references (replaces simple string)
	ShippingAddressID *uint        `gorm:"index" json:"shipping_address_id,omitempty"`
	ShippingAddr      *UserAddress `gorm:"foreignKey:ShippingAddressID" json:"shipping_addr,omitempty"`
	BillingAddressID  *uint        `gorm:"index" json:"billing_address_id,omitempty"`
	BillingAddr       *UserAddress `gorm:"foreignKey:BillingAddressID" json:"billing_addr,omitempty"`
	
	// V2: Order metadata
	OrderNumber     string `gorm:"uniqueIndex" json:"order_number,omitempty"` // Human-readable: ORD-2024-00001
	Notes           string `gorm:"type:text" json:"notes,omitempty"` // Customer notes
	AdminNotes      string `gorm:"type:text" json:"admin_notes,omitempty"`
	
	// V2: Fulfillment details
	FulfillmentStatus string     `gorm:"default:'unfulfilled'" json:"fulfillment_status"` // unfulfilled, partial, fulfilled
	PaymentStatus     string     `gorm:"default:'pending'" json:"payment_status"` // pending, paid, failed, refunded
	
	// V2: Timestamps
	PaidAt       *time.Time `json:"paid_at,omitempty"`
	ShippedAt    *time.Time `json:"shipped_at,omitempty"`
	DeliveredAt  *time.Time `json:"delivered_at,omitempty"`
	CancelledAt  *time.Time `json:"cancelled_at,omitempty"`
	
	// V2: Cancellation details
	CancelReason     string `gorm:"type:text" json:"cancel_reason,omitempty"`
	CancelledBy      *uint  `json:"cancelled_by,omitempty"` // User ID who cancelled
	
	// V2: Source tracking
	OrderSource      string `json:"order_source,omitempty"` // 'web', 'mobile', 'admin'
	IPAddress        string `json:"ip_address,omitempty"`
	UserAgent        string `gorm:"type:text" json:"user_agent,omitempty"`
	
	// V1: Relationships (kept for compatibility)
	User       User        `gorm:"foreignKey:UserID" json:"user,omitempty"`
	OrderItems []OrderItem `gorm:"foreignKey:OrderID" json:"order_items,omitempty"`
	
	// V2: New relationships
	Payments           []Payment            `gorm:"foreignKey:OrderID" json:"payments,omitempty"`
	Shipments          []Shipment           `gorm:"foreignKey:OrderID" json:"shipments,omitempty"`
	StatusHistory      []OrderStatusHistory `gorm:"foreignKey:OrderID" json:"status_history,omitempty"`
	OrderCoupons       []OrderCoupon        `gorm:"foreignKey:OrderID" json:"order_coupons,omitempty"`
	Reviews            []Review             `gorm:"foreignKey:OrderID" json:"reviews,omitempty"`
}

// OrderItem represents individual products within an order
// V2: Enhanced with variant support
type OrderItem struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	
	OrderID   uint    `gorm:"not null" json:"order_id"`   // Foreign key to Order
	ProductID uint    `gorm:"not null" json:"product_id"` // Foreign key to Product
	Quantity  int     `gorm:"not null" json:"quantity"`
	Price     float64 `gorm:"not null" json:"price"` // Price at time of purchase
	
	// V2: Variant support
	VariantID       *uint           `gorm:"index" json:"variant_id,omitempty"`
	Variant         *ProductVariant `gorm:"foreignKey:VariantID" json:"variant,omitempty"`
	VariantSnapshot datatypes.JSON          `gorm:"type:jsonb" json:"variant_snapshot,omitempty"` // Snapshot of variant details at purchase time
	
	// V2: Enhanced pricing
	SubTotal        float64 `json:"sub_total"`         // quantity * price
	DiscountAmount  float64 `json:"discount_amount,omitempty"`
	TaxAmount       float64 `json:"tax_amount,omitempty"`
	FinalPrice      float64 `json:"final_price"`       // sub_total - discount + tax
	
	// V2: Product snapshot (in case product is deleted later)
	ProductSnapshot datatypes.JSON `gorm:"type:jsonb" json:"product_snapshot,omitempty"` // Product details at time of purchase
	
	// V2: Fulfillment tracking
	FulfillmentStatus string     `gorm:"default:'pending'" json:"fulfillment_status"` // pending, fulfilled, cancelled
	WarehouseID       *uint      `json:"warehouse_id,omitempty"`
	Warehouse         *Warehouse `gorm:"foreignKey:WarehouseID" json:"warehouse,omitempty"`
	
	// V1: Relationships (kept for compatibility)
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