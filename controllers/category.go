package controllers

import (
	"ecommerce-backend/config"
	"ecommerce-backend/models"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// ============================================================================
// CATEGORY MANAGEMENT
// ============================================================================

// CategoryInput defines the structure for creating/updating categories
type CategoryInput struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
	ParentID    *uint  `json:"parent_id,omitempty"`
	SortOrder   int    `json:"sort_order"`
	IsActive    bool   `json:"is_active"`
}

// GetCategories returns all categories
// GET /api/v1/categories
func GetCategories(c *gin.Context) {
	var categories []models.Category

	// Optionally get only root categories or all
	parentOnly := c.Query("parent_only") == "true"

	query := config.DB.Model(&models.Category{})
	
	if parentOnly {
		query = query.Where("parent_id IS NULL")
	}

	// Preload children for nested structure
	query = query.Preload("Children").Order("sort_order ASC, name ASC")

	if err := query.Find(&categories).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch categories",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"categories": categories,
	})
}

// GetCategory returns a single category by ID
// GET /api/v1/categories/:id
func GetCategory(c *gin.Context) {
	id := c.Param("id")

	var category models.Category
	if err := config.DB.Preload("Children").
		Preload("Parent").
		Preload("Products").
		First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Category not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"category": category,
	})
}

// CreateCategory creates a new category (Admin only)
// POST /api/v1/categories
func CreateCategory(c *gin.Context) {
	var input CategoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Generate slug from name
	slug := strings.ToLower(strings.ReplaceAll(input.Name, " ", "-"))

	// Check if slug already exists
	var existing models.Category
	if err := config.DB.Where("slug = ?", slug).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Category with this name already exists",
		})
		return
	}

	category := models.Category{
		Name:        input.Name,
		Slug:        slug,
		Description: input.Description,
		ImageURL:    input.ImageURL,
		ParentID:    input.ParentID,
		SortOrder:   input.SortOrder,
		IsActive:    input.IsActive,
	}

	if err := config.DB.Create(&category).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create category",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "Category created successfully",
		"category": category,
	})
}

// UpdateCategory updates an existing category (Admin only)
// PUT /api/v1/categories/:id
func UpdateCategory(c *gin.Context) {
	id := c.Param("id")
	
	var input CategoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	var category models.Category
	if err := config.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Category not found",
		})
		return
	}

	// Update fields
	category.Name = input.Name
	category.Description = input.Description
	category.ImageURL = input.ImageURL
	category.ParentID = input.ParentID
	category.SortOrder = input.SortOrder
	category.IsActive = input.IsActive
	category.Slug = strings.ToLower(strings.ReplaceAll(input.Name, " ", "-"))

	if err := config.DB.Save(&category).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update category",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Category updated successfully",
		"category": category,
	})
}

// DeleteCategory deletes a category (Admin only)
// DELETE /api/v1/categories/:id
func DeleteCategory(c *gin.Context) {
	id := c.Param("id")

	var category models.Category
	if err := config.DB.First(&category, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Category not found",
		})
		return
	}

	// Check if category has children
	var childCount int64
	config.DB.Model(&models.Category{}).Where("parent_id = ?", id).Count(&childCount)
	if childCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Cannot delete category with subcategories",
		})
		return
	}

	if err := config.DB.Delete(&category).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete category",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Category deleted successfully",
	})
}

// ============================================================================
// BRAND MANAGEMENT
// ============================================================================

// BrandInput defines the structure for creating/updating brands
type BrandInput struct {
	Name            string `json:"name" binding:"required"`
	Description     string `json:"description"`
	LogoURL         string `json:"logo_url"`
	Website         string `json:"website"`
	IsActive        bool   `json:"is_active"`
	MetaTitle       string `json:"meta_title"`
	MetaDescription string `json:"meta_description"`
}

// GetBrands returns all brands
// GET /api/v1/brands
func GetBrands(c *gin.Context) {
	var brands []models.Brand

	query := config.DB.Model(&models.Brand{})

	// Filter active only
	if c.Query("active") == "true" {
		query = query.Where("is_active = ?", true)
	}

	if err := query.Order("name ASC").Find(&brands).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch brands",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"brands": brands,
	})
}

// GetBrand returns a single brand by ID
// GET /api/v1/brands/:id
func GetBrand(c *gin.Context) {
	id := c.Param("id")

	var brand models.Brand
	if err := config.DB.Preload("Products").First(&brand, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Brand not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"brand": brand,
	})
}

// CreateBrand creates a new brand (Admin only)
// POST /api/v1/brands
func CreateBrand(c *gin.Context) {
	var input BrandInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Generate slug
	slug := strings.ToLower(strings.ReplaceAll(input.Name, " ", "-"))

	// Check if slug exists
	var existing models.Brand
	if err := config.DB.Where("slug = ?", slug).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Brand with this name already exists",
		})
		return
	}

	brand := models.Brand{
		Name:            input.Name,
		Slug:            slug,
		Description:     input.Description,
		LogoURL:         input.LogoURL,
		Website:         input.Website,
		IsActive:        input.IsActive,
		MetaTitle:       input.MetaTitle,
		MetaDescription: input.MetaDescription,
	}

	if err := config.DB.Create(&brand).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create brand",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Brand created successfully",
		"brand":   brand,
	})
}

// UpdateBrand updates an existing brand (Admin only)
// PUT /api/v1/brands/:id
func UpdateBrand(c *gin.Context) {
	id := c.Param("id")
	
	var input BrandInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	var brand models.Brand
	if err := config.DB.First(&brand, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Brand not found",
		})
		return
	}

	brand.Name = input.Name
	brand.Slug = strings.ToLower(strings.ReplaceAll(input.Name, " ", "-"))
	brand.Description = input.Description
	brand.LogoURL = input.LogoURL
	brand.Website = input.Website
	brand.IsActive = input.IsActive
	brand.MetaTitle = input.MetaTitle
	brand.MetaDescription = input.MetaDescription

	if err := config.DB.Save(&brand).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update brand",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Brand updated successfully",
		"brand":   brand,
	})
}

// DeleteBrand deletes a brand (Admin only)
// DELETE /api/v1/brands/:id
func DeleteBrand(c *gin.Context) {
	id := c.Param("id")

	var brand models.Brand
	if err := config.DB.First(&brand, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Brand not found",
		})
		return
	}

	// Check if brand has products
	var productCount int64
	config.DB.Model(&models.Product{}).Where("brand_id = ?", id).Count(&productCount)
	if productCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Cannot delete brand with associated products",
		})
		return
	}

	if err := config.DB.Delete(&brand).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete brand",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Brand deleted successfully",
	})
}