package models

import (
	"time"

	"gorm.io/gorm"
)

// ============================================================================
// PAYMENT SYSTEM
// ============================================================================

// Payment represents a payment for an order
type Payment struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	OrderID uint  `gorm:"not null;index" json:"order_id"`
	Order   Order `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	
	// Payment details
	Amount         float64 `gorm:"not null" json:"amount"`
	Currency       string  `gorm:"default:'USD'" json:"currency"`
	PaymentMethod  string  `gorm:"not null" json:"payment_method"` // 'credit_card', 'paypal', 'stripe', etc.
	Status         string  `gorm:"not null;default:'pending'" json:"status"` // 'pending', 'processing', 'completed', 'failed', 'refunded'
	
	// Payment provider details
	Provider           string `json:"provider,omitempty"`            // 'stripe', 'paypal', 'razorpay'
	ProviderPaymentID  string `gorm:"index" json:"provider_payment_id,omitempty"` // External payment ID
	ProviderCustomerID string `json:"provider_customer_id,omitempty"`
	
	// Card/payment info (last 4 digits only for security)
	CardLast4      string `json:"card_last4,omitempty"`
	CardBrand      string `json:"card_brand,omitempty"`      // 'visa', 'mastercard'
	CardExpMonth   int    `json:"card_exp_month,omitempty"`
	CardExpYear    int    `json:"card_exp_year,omitempty"`
	
	// Transaction metadata
	IPAddress      string     `json:"ip_address,omitempty"`
	UserAgent      string     `gorm:"type:text" json:"user_agent,omitempty"`
	FailureReason  string     `gorm:"type:text" json:"failure_reason,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
	RefundedAt     *time.Time `json:"refunded_at,omitempty"`
	RefundAmount   float64    `json:"refund_amount,omitempty"`
	
	// Relationships
	Transactions []PaymentTransaction `gorm:"foreignKey:PaymentID" json:"transactions,omitempty"`
}

// PaymentTransaction represents individual payment attempts/events
type PaymentTransaction struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	PaymentID uint    `gorm:"not null;index" json:"payment_id"`
	Payment   Payment `gorm:"foreignKey:PaymentID" json:"-"`
	
	// Transaction details
	Amount            float64 `gorm:"not null" json:"amount"`
	TransactionType   string  `gorm:"not null" json:"transaction_type"` // 'charge', 'refund', 'void'
	Status            string  `gorm:"not null" json:"status"`           // 'success', 'failed', 'pending'
	TransactionID     string  `gorm:"index" json:"transaction_id"`      // Provider transaction ID
	
	// Response data
	ResponseCode    string `json:"response_code,omitempty"`
	ResponseMessage string `gorm:"type:text" json:"response_message,omitempty"`
	RawResponse     string `gorm:"type:jsonb" json:"raw_response,omitempty"` // Full provider response
	
	// Audit
	ProcessedAt *time.Time `json:"processed_at,omitempty"`
}

// ============================================================================
// SHIPMENT & TRACKING
// ============================================================================

// Shipment represents a shipment for an order
type Shipment struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	OrderID uint  `gorm:"not null;index" json:"order_id"`
	Order   Order `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	
	// Shipment details
	TrackingNumber string `gorm:"uniqueIndex" json:"tracking_number"`
	Carrier        string `json:"carrier"` // 'UPS', 'FedEx', 'USPS', 'DHL'
	ShippingMethod string `json:"shipping_method"` // 'standard', 'express', 'overnight'
	
	// Status tracking
	Status         string     `gorm:"not null;default:'pending'" json:"status"` // 'pending', 'picked', 'shipped', 'in_transit', 'out_for_delivery', 'delivered', 'failed'
	ShippedAt      *time.Time `json:"shipped_at,omitempty"`
	DeliveredAt    *time.Time `json:"delivered_at,omitempty"`
	EstimatedDelivery *time.Time `json:"estimated_delivery,omitempty"`
	
	// Costs
	ShippingCost   float64 `json:"shipping_cost"`
	InsuranceCost  float64 `json:"insurance_cost,omitempty"`
	TotalCost      float64 `json:"total_cost"`
	
	// Package details
	Weight         float64 `json:"weight,omitempty"`         // in kg
	Length         float64 `json:"length,omitempty"`         // in cm
	Width          float64 `json:"width,omitempty"`
	Height         float64 `json:"height,omitempty"`
	PackageCount   int     `gorm:"default:1" json:"package_count"`
	
	// Shipping address (snapshot at time of shipment)
	ShippingAddress string `gorm:"type:jsonb" json:"shipping_address"`
	
	// Warehouse shipped from
	WarehouseID *uint      `json:"warehouse_id,omitempty"`
	Warehouse   *Warehouse `gorm:"foreignKey:WarehouseID" json:"warehouse,omitempty"`
	
	// Notes
	Notes string `gorm:"type:text" json:"notes,omitempty"`
}

// ============================================================================
// REVIEWS & RATINGS
// ============================================================================

// Review represents a product review by a user
type Review struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Who wrote the review
	UserID uint `gorm:"not null;index" json:"user_id"`
	User   User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	
	// What's being reviewed
	ProductID uint    `gorm:"not null;index" json:"product_id"`
	Product   Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	
	// Optional: Link to order (verified purchase)
	OrderID      *uint       `gorm:"index" json:"order_id,omitempty"`
	Order        *Order      `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	IsVerified   bool        `gorm:"default:false" json:"is_verified"` // Purchased the product
	
	// Review content
	Rating       int    `gorm:"not null;check:rating >= 1 AND rating <= 5" json:"rating"` // 1-5 stars
	Title        string `gorm:"not null" json:"title"`
	Comment      string `gorm:"type:text;not null" json:"comment"`
	
	// Media attachments (images/videos of the product)
	Images       string `gorm:"type:jsonb" json:"images,omitempty"`       // Array of image URLs
	Videos       string `gorm:"type:jsonb" json:"videos,omitempty"`       // Array of video URLs
	
	// Moderation
	Status       string `gorm:"default:'pending'" json:"status"` // 'pending', 'approved', 'rejected'
	IsPublished  bool   `gorm:"default:false" json:"is_published"`
	ModeratedAt  *time.Time `json:"moderated_at,omitempty"`
	ModeratedBy  *uint  `json:"moderated_by,omitempty"` // Admin user ID
	
	// Helpfulness voting
	HelpfulCount   int `gorm:"default:0" json:"helpful_count"`
	UnhelpfulCount int `gorm:"default:0" json:"unhelpful_count"`
	
	// Seller response
	SellerResponse   string     `gorm:"type:text" json:"seller_response,omitempty"`
	SellerRespondedAt *time.Time `json:"seller_responded_at,omitempty"`
}

// ============================================================================
// ORDER STATUS HISTORY
// ============================================================================

// OrderStatusHistory tracks all status changes for an order
type OrderStatusHistory struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`

	OrderID uint  `gorm:"not null;index" json:"order_id"`
	Order   Order `gorm:"foreignKey:OrderID" json:"-"`
	
	// Status change details
	FromStatus string `json:"from_status,omitempty"` // Previous status
	ToStatus   string `gorm:"not null" json:"to_status"` // New status
	
	// Who made the change
	ChangedBy     *uint  `json:"changed_by,omitempty"` // Admin/System user ID
	ChangedByType string `json:"changed_by_type"` // 'admin', 'system', 'customer'
	
	// Additional context
	Notes     string `gorm:"type:text" json:"notes,omitempty"`
	IPAddress string `json:"ip_address,omitempty"`
	
	// Notification sent
	NotificationSent bool       `gorm:"default:false" json:"notification_sent"`
	NotifiedAt       *time.Time `json:"notified_at,omitempty"`
}

// ============================================================================
// NOTIFICATION SYSTEM
// ============================================================================

// Notification represents user notifications
type Notification struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	UserID uint `gorm:"not null;index" json:"user_id"`
	User   User `gorm:"foreignKey:UserID" json:"user,omitempty"`
	
	// Notification details
	Type    string `gorm:"not null;index" json:"type"` // 'order', 'payment', 'shipment', 'promotion', 'system'
	Title   string `gorm:"not null" json:"title"`
	Message string `gorm:"type:text;not null" json:"message"`
	
	// Related entities (optional)
	OrderID   *uint `json:"order_id,omitempty"`
	ProductID *uint `json:"product_id,omitempty"`
	
	// Delivery channels
	Channels string `gorm:"type:jsonb" json:"channels"` // ['email', 'sms', 'push', 'in_app']
	
	// Status
	IsRead    bool       `gorm:"default:false;index" json:"is_read"`
	ReadAt    *time.Time `json:"read_at,omitempty"`
	
	// Email specific
	EmailSent    bool       `gorm:"default:false" json:"email_sent"`
	EmailSentAt  *time.Time `json:"email_sent_at,omitempty"`
	
	// SMS specific
	SMSSent      bool       `gorm:"default:false" json:"sms_sent"`
	SMSSentAt    *time.Time `json:"sms_sent_at,omitempty"`
	
	// Push notification
	PushSent     bool       `gorm:"default:false" json:"push_sent"`
	PushSentAt   *time.Time `json:"push_sent_at,omitempty"`
	
	// Priority & expiry
	Priority  string     `gorm:"default:'normal'" json:"priority"` // 'low', 'normal', 'high', 'urgent'
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	
	// Action button (optional)
	ActionURL  string `json:"action_url,omitempty"`
	ActionText string `json:"action_text,omitempty"`
	
	// Additional data
	Metadata string `gorm:"type:jsonb" json:"metadata,omitempty"`
}

// ============================================================================
// AUDIT LOG
// ============================================================================

// AuditLog tracks all important system actions for compliance
type AuditLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`

	// Who performed the action
	UserID   *uint  `gorm:"index" json:"user_id,omitempty"`
	User     *User  `gorm:"foreignKey:UserID" json:"user,omitempty"`
	UserEmail string `json:"user_email,omitempty"` // Store email in case user is deleted
	
	// What was done
	Action       string `gorm:"not null;index" json:"action"` // 'create', 'update', 'delete', 'login', 'logout'
	EntityType   string `gorm:"not null;index" json:"entity_type"` // 'order', 'product', 'user', 'payment'
	EntityID     uint   `gorm:"index" json:"entity_id,omitempty"`
	
	// Changes made
	OldValues    string `gorm:"type:jsonb" json:"old_values,omitempty"` // Before
	NewValues    string `gorm:"type:jsonb" json:"new_values,omitempty"` // After
	ChangedFields string `gorm:"type:jsonb" json:"changed_fields,omitempty"` // List of changed fields
	
	// Context
	Description  string `gorm:"type:text" json:"description"`
	IPAddress    string `json:"ip_address"`
	UserAgent    string `gorm:"type:text" json:"user_agent,omitempty"`
	RequestURL   string `json:"request_url,omitempty"`
	RequestMethod string `json:"request_method,omitempty"`
	
	// Result
	Status       string `json:"status"` // 'success', 'failed'
	ErrorMessage string `gorm:"type:text" json:"error_message,omitempty"`
	
	// Additional metadata
	Metadata string `gorm:"type:jsonb" json:"metadata,omitempty"`
}

// ============================================================================
// WISHLIST (Bonus Feature)
// ============================================================================

// Wishlist represents a user's saved items
type Wishlist struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	UserID    uint    `gorm:"not null;index" json:"user_id"`
	User      User    `gorm:"foreignKey:UserID" json:"user,omitempty"`
	ProductID uint    `gorm:"not null;index" json:"product_id"`
	Product   Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	
	// Optional: Specific variant
	VariantID *uint           `json:"variant_id,omitempty"`
	Variant   *ProductVariant `gorm:"foreignKey:VariantID" json:"variant,omitempty"`
	
	// Notification preferences
	NotifyOnDiscount    bool `gorm:"default:false" json:"notify_on_discount"`
	NotifyOnRestock     bool `gorm:"default:false" json:"notify_on_restock"`
	
	// Tracking
	AddedFromURL string `json:"added_from_url,omitempty"`
	Notes        string `gorm:"type:text" json:"notes,omitempty"`
}

// ============================================================================
// TABLE NAME METHODS
// ============================================================================

func (Category) TableName() string              { return "categories" }
func (Brand) TableName() string                 { return "brands" }
func (ProductVariant) TableName() string        { return "product_variants" }
func (Warehouse) TableName() string             { return "warehouses" }
func (InventoryRecord) TableName() string       { return "inventory_records" }
func (Cart) TableName() string                  { return "carts" }
func (CartItem) TableName() string              { return "cart_items" }
func (UserAddress) TableName() string           { return "user_addresses" }
func (Coupon) TableName() string                { return "coupons" }
func (OrderCoupon) TableName() string           { return "order_coupons" }
func (Payment) TableName() string               { return "payments" }
func (PaymentTransaction) TableName() string    { return "payment_transactions" }
func (Shipment) TableName() string              { return "shipments" }
func (Review) TableName() string                { return "reviews" }
func (OrderStatusHistory) TableName() string    { return "order_status_histories" }
func (Notification) TableName() string          { return "notifications" }
func (AuditLog) TableName() string              { return "audit_logs" }
func (Wishlist) TableName() string              { return "wishlists" }