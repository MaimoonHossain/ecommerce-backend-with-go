package controllers

import (
	"ecommerce-backend/config"
	"ecommerce-backend/models"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ProductInput defines the structure for creating/updating products
type ProductInput struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"` // Must be greater than 0
	Stock       int     `json:"stock" binding:"required,gte=0"` // Must be >= 0
	Category    string  `json:"category"`
	ImageURL    string  `json:"image_url"`
	SKU         string  `json:"sku" binding:"required"`
}

type UpdateProductInput struct {
	Name             *string         `json:"name"`
	Description      *string         `json:"description"`
	Price            *float64        `json:"price"`
	Stock            *int            `json:"stock"`
	Category         *string         `json:"category"`
	ImageURL         *string         `json:"image_url"`
	SKU              *string         `json:"sku"`
	ShortDescription *string         `json:"short_description"`
	Images           *json.RawMessage `json:"images"`
	Specifications   *json.RawMessage `json:"specifications"`
	IsActive         *bool           `json:"is_active"`
	IsFeatured       *bool           `json:"is_featured"`
	IsOnSale         *bool           `json:"is_on_sale"`
	RequiresShipping *bool           `json:"requires_shipping"`
}


// GetProducts returns all products with optional filtering
// GET /api/products?category=electronics&search=phone
func GetProducts(c *gin.Context) {
	var products []models.Product

	// Start building the query
	query := config.DB.Model(&models.Product{})

	// Filter by category if provided
	if category := c.Query("category"); category != "" {
		query = query.Where("category = ?", category)
	}

	// Search by name or description
	if search := c.Query("search"); search != "" {
		query = query.Where("name ILIKE ? OR description ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	// Get total count for pagination
	var total int64
	query.Count(&total)

	// Execute query with pagination
	if err := query.Offset(offset).Limit(limit).Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch products",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"products": products,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"total_pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

// GetProduct returns a single product by ID
// GET /api/products/:id
func GetProduct(c *gin.Context) {
	id := c.Param("id")

	var product models.Product
	if err := config.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Product not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"product": product,
	})
}

// CreateProduct adds a new product (Admin only)
// POST /api/products
func CreateProduct(c *gin.Context) {
	var input ProductInput

	// Validate input
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Check if SKU already exists
	var existingProduct models.Product
	if err := config.DB.Where("sku = ?", input.SKU).First(&existingProduct).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Product with this SKU already exists",
		})
		return
	}

	// Create product
	product := models.Product{
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
		Category:    input.Category,
		ImageURL:    input.ImageURL,
		SKU:         input.SKU,
	}

	if err := config.DB.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create product",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Product created successfully",
		"product": product,
	})
}

// UpdateProduct modifies an existing product (Admin only)
// PUT /api/products/:id
func UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var input UpdateProductInput

	// Validate input
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Find product
	var product models.Product
	if err := config.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Product not found",
		})
		return
	}

	// Check if new SKU conflicts with another product
	if input.SKU != nil && *input.SKU != product.SKU {
		var existingProduct models.Product
		if err := config.DB.Where("sku = ? AND id != ?", input.SKU, id).First(&existingProduct).Error; err == nil {
			c.JSON(http.StatusConflict, gin.H{
				"error": "Another product with this SKU already exists",
			})
			return
		}
	}

	// Update fields
	// product.Name = input.Name
	// product.Description = input.Description
	// product.Price = input.Price
	// product.Stock = input.Stock
	// product.Category = input.Category
	// product.ImageURL = input.ImageURL
	// product.SKU = input.SKU

	// Update only fields provided
	// Update only provided fields
	if input.Name != nil {
		product.Name = *input.Name
	}
	if input.Description != nil {
		product.Description = *input.Description
	}
	if input.Price != nil {
		product.Price = *input.Price
	}
	if input.Stock != nil {
		product.Stock = *input.Stock
	}
	if input.Category != nil {
		product.Category = *input.Category
	}
	if input.ImageURL != nil {
		product.ImageURL = *input.ImageURL
	}
	if input.SKU != nil {
		// Optionally check SKU uniqueness here
		product.SKU = *input.SKU
	}

	if err := config.DB.Save(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update product",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Product updated successfully",
		"product": product,
	})
}

// DeleteProduct removes a product (Admin only)
// DELETE /api/products/:id
func DeleteProduct(c *gin.Context) {
	id := c.Param("id")

	var product models.Product
	if err := config.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Product not found",
		})
		return
	}

	// Soft delete (sets deleted_at timestamp)
	if err := config.DB.Delete(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete product",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Product deleted successfully",
	})
}