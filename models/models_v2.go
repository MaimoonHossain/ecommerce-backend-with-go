package models

import (
	"time"

	"gorm.io/gorm"
)

// ============================================================================
// CATEGORY MANAGEMENT - Nested categories with hierarchy
// ============================================================================

// Category represents a product category with nested structure
// Example: Electronics > Phones > Smartphones
type Category struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Name        string  `gorm:"not null" json:"name"`
	Slug        string  `gorm:"uniqueIndex;not null" json:"slug"` // URL-friendly: electronics-phones
	Description string  `gorm:"type:text" json:"description"`
	ImageURL    string  `json:"image_url"`
	IsActive    bool    `gorm:"default:true" json:"is_active"`
	SortOrder   int     `gorm:"default:0" json:"sort_order"` // For display ordering
	
	// Nested category support
	ParentID *uint      `json:"parent_id,omitempty"`          // NULL for root categories
	Parent   *Category  `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Children []Category `gorm:"foreignKey:ParentID" json:"children,omitempty"`
	
	// Relationships
	Products []Product `gorm:"many2many:product_categories;" json:"products,omitempty"`
}

// ============================================================================
// BRAND MANAGEMENT
// ============================================================================

// Brand represents product manufacturers/brands
type Brand struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Name        string `gorm:"uniqueIndex;not null" json:"name"`
	Slug        string `gorm:"uniqueIndex;not null" json:"slug"`
	Description string `gorm:"type:text" json:"description"`
	LogoURL     string `json:"logo_url"`
	Website     string `json:"website"`
	IsActive    bool   `gorm:"default:true" json:"is_active"`
	
	// SEO & Marketing
	MetaTitle       string `json:"meta_title,omitempty"`
	MetaDescription string `json:"meta_description,omitempty"`
	
	// Relationships
	Products []Product `gorm:"foreignKey:BrandID" json:"products,omitempty"`
}

// ============================================================================
// ENHANCED PRODUCT WITH VARIANTS
// ============================================================================

// ProductVariant represents different versions of a product (size, color, etc.)
// Example: iPhone 15 Pro - 256GB - Space Black
type ProductVariant struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	ProductID uint    `gorm:"not null;index" json:"product_id"`
	Product   Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	
	// Variant specific details
	SKU           string  `gorm:"uniqueIndex;not null" json:"sku"` // Unique per variant
	Barcode       string  `gorm:"index" json:"barcode,omitempty"`
	Price         float64 `gorm:"not null" json:"price"`
	CompareAtPrice float64 `json:"compare_at_price,omitempty"` // Original price for discounts
	CostPrice     float64 `json:"cost_price,omitempty"`        // For profit calculations
	
	// Variant attributes (stored as JSON for flexibility)
	// Example: {"size": "Large", "color": "Red", "material": "Cotton"}
	Attributes string `gorm:"type:jsonb" json:"attributes"`
	
	// Stock & inventory
	Stock      int  `gorm:"not null;default:0" json:"stock"`
	LowStock   int  `gorm:"default:5" json:"low_stock_threshold"`
	IsActive   bool `gorm:"default:true" json:"is_active"`
	IsDefault  bool `gorm:"default:false" json:"is_default"` // Default variant to show
	
	// Physical properties
	Weight      float64 `json:"weight,omitempty"`       // in kg
	Length      float64 `json:"length,omitempty"`       // in cm
	Width       float64 `json:"width,omitempty"`        // in cm
	Height      float64 `json:"height,omitempty"`       // in cm
	
	// Images specific to this variant
	Images string `gorm:"type:jsonb" json:"images,omitempty"` // Array of image URLs
	
	// Relationships
	InventoryRecords []InventoryRecord `gorm:"foreignKey:VariantID" json:"-"`
	CartItems        []CartItem        `gorm:"foreignKey:VariantID" json:"-"`
	OrderItems       []OrderItem       `gorm:"foreignKey:VariantID" json:"-"`
}

// ============================================================================
// WAREHOUSE & INVENTORY MANAGEMENT
// ============================================================================

// Warehouse represents physical storage locations
type Warehouse struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Name        string `gorm:"not null" json:"name"`
	Code        string `gorm:"uniqueIndex;not null" json:"code"` // WH001, WH002
	Address     string `gorm:"type:text" json:"address"`
	City        string `json:"city"`
	State       string `json:"state"`
	Country     string `json:"country"`
	ZipCode     string `json:"zip_code"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	IsActive    bool   `gorm:"default:true" json:"is_active"`
	IsPrimary   bool   `gorm:"default:false" json:"is_primary"` // Main warehouse
	
	// Relationships
	InventoryRecords []InventoryRecord `gorm:"foreignKey:WarehouseID" json:"-"`
}

// InventoryRecord tracks stock at each warehouse for each variant
type InventoryRecord struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	VariantID   uint            `gorm:"not null;index" json:"variant_id"`
	Variant     ProductVariant  `gorm:"foreignKey:VariantID" json:"variant,omitempty"`
	WarehouseID uint            `gorm:"not null;index" json:"warehouse_id"`
	Warehouse   Warehouse       `gorm:"foreignKey:WarehouseID" json:"warehouse,omitempty"`
	
	Quantity       int    `gorm:"not null;default:0" json:"quantity"`
	ReservedQty    int    `gorm:"default:0" json:"reserved_qty"` // Reserved for pending orders
	AvailableQty   int    `gorm:"default:0" json:"available_qty"` // quantity - reserved_qty
	LowStockAlert  int    `gorm:"default:10" json:"low_stock_alert"`
	Location       string `json:"location,omitempty"` // Shelf/Aisle location in warehouse
	LastRestocked  *time.Time `json:"last_restocked,omitempty"`
}

// ============================================================================
// SHOPPING CART
// ============================================================================

// Cart represents a user's shopping cart
type Cart struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	UserID      uint       `gorm:"uniqueIndex;not null" json:"user_id"` // One cart per user
	User        User       `gorm:"foreignKey:UserID" json:"user,omitempty"`
	SessionID   string     `gorm:"index" json:"session_id,omitempty"` // For guest carts
	
	// Cart totals (calculated)
	SubTotal       float64 `json:"sub_total"`
	TaxAmount      float64 `json:"tax_amount"`
	ShippingAmount float64 `json:"shipping_amount"`
	DiscountAmount float64 `json:"discount_amount"`
	TotalAmount    float64 `json:"total_amount"`
	
	// Applied discounts
	CouponCode *string `json:"coupon_code,omitempty"`
	CouponID   *uint   `json:"coupon_id,omitempty"`
	Coupon     *Coupon `gorm:"foreignKey:CouponID" json:"coupon,omitempty"`
	
	// Cart state
	IsActive   bool       `gorm:"default:true" json:"is_active"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"` // For abandoned cart recovery
	
	// Relationships
	Items []CartItem `gorm:"foreignKey:CartID" json:"items,omitempty"`
}

// CartItem represents individual items in a cart
// CartItem represents individual items in a cart
type CartItem struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	CartID    uint    `gorm:"not null;index" json:"cart_id"`
	Cart      Cart    `gorm:"foreignKey:CartID" json:"-"`
	ProductID uint    `gorm:"not null;index" json:"product_id"` // ✅ ADDED - Always required
	Product   Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	VariantID *uint   `gorm:"index" json:"variant_id,omitempty"` // ✅ FIXED - Optional pointer
	Variant   *ProductVariant `gorm:"foreignKey:VariantID" json:"variant,omitempty"` // ✅ FIXED - Pointer
	
	Quantity  int     `gorm:"not null" json:"quantity"`
	Price     float64 `gorm:"not null" json:"price"` // Price at time of adding to cart
	SubTotal  float64 `json:"sub_total"`             // quantity * price
	
	// Item-level discount (if any)
	DiscountAmount float64 `json:"discount_amount"`
	FinalPrice     float64 `json:"final_price"` // sub_total - discount_amount
}
// ============================================================================
// USER ADDRESS MANAGEMENT
// ============================================================================

// UserAddress represents shipping/billing addresses
type UserAddress struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	UserID uint `gorm:"not null;index" json:"user_id"`
	User   User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	
	// Address type
	Type string `gorm:"not null" json:"type"` // 'shipping' or 'billing'
	
	// Contact information
	FirstName string `gorm:"not null" json:"first_name"`
	LastName  string `gorm:"not null" json:"last_name"`
	Phone     string `gorm:"not null" json:"phone"`
	Email     string `json:"email,omitempty"`
	
	// Address details
	AddressLine1 string `gorm:"not null" json:"address_line1"`
	AddressLine2 string `json:"address_line2,omitempty"`
	City         string `gorm:"not null" json:"city"`
	State        string `gorm:"not null" json:"state"`
	Country      string `gorm:"not null" json:"country"`
	ZipCode      string `gorm:"not null" json:"zip_code"`
	
	// Flags
	IsDefault bool `gorm:"default:false" json:"is_default"` // Default address
	IsActive  bool `gorm:"default:true" json:"is_active"`
	
	// Delivery instructions
	Instructions string `gorm:"type:text" json:"instructions,omitempty"`
}

// ============================================================================
// COUPON & PROMOTION SYSTEM
// ============================================================================

// Coupon represents discount coupons
type Coupon struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Code        string `gorm:"uniqueIndex;not null" json:"code"` // SUMMER2024
	Name        string `gorm:"not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
	
	// Discount configuration
	DiscountType  string  `gorm:"not null" json:"discount_type"` // 'percentage', 'fixed', 'free_shipping'
	DiscountValue float64 `gorm:"not null" json:"discount_value"` // 10 (for 10% or $10)
	MaxDiscount   float64 `json:"max_discount,omitempty"`        // Maximum discount amount
	MinPurchase   float64 `json:"min_purchase,omitempty"`        // Minimum order value required
	
	// Usage limits
	UsageLimit      int  `json:"usage_limit,omitempty"`       // Total times coupon can be used
	UsagePerUser    int  `json:"usage_per_user,omitempty"`    // Times per user
	CurrentUsage    int  `gorm:"default:0" json:"current_usage"`
	IsActive        bool `gorm:"default:true" json:"is_active"`
	IsSingleUse     bool `gorm:"default:false" json:"is_single_use"`
	
	// Validity period
	StartDate *time.Time `json:"start_date,omitempty"`
	EndDate   *time.Time `json:"end_date,omitempty"`
	
	// Applicable products/categories (optional - NULL means all products)
	ApplicableProducts   string `gorm:"type:jsonb" json:"applicable_products,omitempty"`   // Product IDs
	ApplicableCategories string `gorm:"type:jsonb" json:"applicable_categories,omitempty"` // Category IDs
	
	// Relationships
	OrderCoupons []OrderCoupon `gorm:"foreignKey:CouponID" json:"-"`
}

// OrderCoupon links coupons to orders (tracks usage)
type OrderCoupon struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`

	OrderID       uint    `gorm:"not null;index" json:"order_id"`
	CouponID      uint    `gorm:"not null;index" json:"coupon_id"`
	Coupon        Coupon  `gorm:"foreignKey:CouponID" json:"coupon,omitempty"`
	DiscountAmount float64 `json:"discount_amount"` // Actual discount applied
}

// To be continued in next artifact...