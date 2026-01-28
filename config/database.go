package config

import (
	"ecommerce-backend/models"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB is the global database connection
// We export this so other packages can use it
var DB *gorm.DB

// ConnectDatabase establishes a connection to PostgreSQL
// and runs automatic migrations to create/update tables
func ConnectDatabase() {
	// Get database credentials from environment variables
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	// DSN = Data Source Name (connection string)
	// This is the format PostgreSQL expects
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)

	// Open connection to database
	// &gorm.Config{} allows us to configure GORM behavior
	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		// Logger configuration
		// In development, we want to see all SQL queries
		Logger: logger.Default.LogMode(logger.Info),
		
		// Automatically handle created_at, updated_at fields
		NowFunc: func() time.Time {
			return time.Now().Local()
		},
	})

	// Handle connection errors
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("✅ Database connection established successfully")

	// Auto Migration - GORM will create/update tables automatically
	// V1 Models (original)
	err = DB.AutoMigrate(
		&models.User{},
		&models.Product{},
		&models.Order{},
		&models.OrderItem{},
	)
	if err != nil {
		log.Fatal("Failed to migrate V1 models:", err)
	}
	log.Println("✅ V1 database migration completed successfully")

	// V2 Models (enterprise features)
	err = DB.AutoMigrate(
		// Category & Brand
		&models.Category{},
		&models.Brand{},
		
		// Product variants & inventory
		&models.ProductVariant{},
		&models.Warehouse{},
		&models.InventoryRecord{},
		
		// Shopping cart
		&models.Cart{},
		&models.CartItem{},
		
		// User addresses
		&models.UserAddress{},
		
		// Coupons & discounts
		&models.Coupon{},
		&models.OrderCoupon{},
		
		// Payments
		&models.Payment{},
		&models.PaymentTransaction{},
		
		// Shipments
		&models.Shipment{},
		
		// Reviews
		&models.Review{},
		
		// Order tracking
		&models.OrderStatusHistory{},
		
		// Notifications
		&models.Notification{},
		
		// Audit logs
		&models.AuditLog{},
		
		// Wishlist
		&models.Wishlist{},
	)
	if err != nil {
		log.Fatal("Failed to migrate V2 models:", err)
	}
	log.Println("✅ V2 database migration completed successfully")
	log.Println("🎉 All database tables created/updated successfully!")
	
	// Create indexes for better performance
	createIndexes(DB)
}

// GetDB returns the database instance
// This is useful when you need to access DB from other packages
func GetDB() *gorm.DB {
	return DB
}

// createIndexes creates additional database indexes for performance
func createIndexes(db *gorm.DB) {
	// Composite indexes for frequently queried combinations
	db.Exec("CREATE INDEX IF NOT EXISTS idx_products_brand_active ON products(brand_id, is_active)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_products_featured ON products(is_featured, is_active)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_user_status ON orders(user_id, status)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_dates ON orders(created_at, status)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_inventory_warehouse_variant ON inventory_records(warehouse_id, variant_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_reviews_product_status ON reviews(product_id, status)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_notifications_user_read ON notifications(user_id, is_read)")
	
	log.Println("✅ Additional indexes created for performance optimization")
}