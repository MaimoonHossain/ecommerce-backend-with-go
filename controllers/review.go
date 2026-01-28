package controllers

import (
	"ecommerce-backend/config"
	"ecommerce-backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ReviewInput defines the structure for creating reviews
type ReviewInput struct {
	ProductID uint     `json:"product_id" binding:"required"`
	OrderID   *uint    `json:"order_id,omitempty"` // Optional: for verified purchases
	Rating    int      `json:"rating" binding:"required,min=1,max=5"`
	Title     string   `json:"title" binding:"required"`
	Comment   string   `json:"comment" binding:"required"`
	Images    []string `json:"images,omitempty"`
	Videos    []string `json:"videos,omitempty"`
}

// GetProductReviews returns all reviews for a product
// GET /api/v1/products/:id/reviews
func GetProductReviews(c *gin.Context) {
	productID := c.Param("id")

	var reviews []models.Review
	
	query := config.DB.Where("product_id = ? AND is_published = ?", productID, true).
		Preload("User").
		Order("created_at DESC")

	// Filter by rating
	if rating := c.Query("rating"); rating != "" {
		query = query.Where("rating = ?", rating)
	}

	// Filter verified purchases only
	if c.Query("verified") == "true" {
		query = query.Where("is_verified = ?", true)
	}

	if err := query.Find(&reviews).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch reviews",
		})
		return
	}

	// Calculate review statistics
	var stats struct {
		TotalReviews int64
		AverageRating float64
		RatingDistribution map[int]int64
	}

	config.DB.Model(&models.Review{}).
		Where("product_id = ? AND is_published = ?", productID, true).
		Count(&stats.TotalReviews)

	config.DB.Model(&models.Review{}).
		Where("product_id = ? AND is_published = ?", productID, true).
		Select("COALESCE(AVG(rating), 0)").
		Scan(&stats.AverageRating)

	// Rating distribution
	stats.RatingDistribution = make(map[int]int64)
	for i := 1; i <= 5; i++ {
		var count int64
		config.DB.Model(&models.Review{}).
			Where("product_id = ? AND is_published = ? AND rating = ?", productID, true, i).
			Count(&count)
		stats.RatingDistribution[i] = count
	}

	c.JSON(http.StatusOK, gin.H{
		"reviews": reviews,
		"stats":   stats,
	})
}

// CreateReview creates a new review
// POST /api/v1/reviews
func CreateReview(c *gin.Context) {
	var input ReviewInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userID, _ := c.Get("user_id")
	currentUserID := userID.(uint)

	// Check if product exists
	var product models.Product
	if err := config.DB.First(&product, input.ProductID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Product not found",
		})
		return
	}

	// Check if user already reviewed this product
	var existingReview models.Review
	err := config.DB.Where("user_id = ? AND product_id = ?", currentUserID, input.ProductID).
		First(&existingReview).Error
	
	if err == nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": "You have already reviewed this product",
		})
		return
	}

	// Check if this is a verified purchase
	isVerified := false
	if input.OrderID != nil {
		var order models.Order
		err := config.DB.Where("id = ? AND user_id = ? AND status = ?", 
			*input.OrderID, currentUserID, "delivered").
			Preload("OrderItems", "product_id = ?", input.ProductID).
			First(&order).Error
		
		if err == nil && len(order.OrderItems) > 0 {
			isVerified = true
		}
	}

	// Convert images and videos to JSON
	var imagesJSON, videosJSON string
	if len(input.Images) > 0 {
		// In production, you'd store this properly as JSON
		imagesJSON = `["` + input.Images[0] + `"]` // Simplified
	}
	if len(input.Videos) > 0 {
		videosJSON = `["` + input.Videos[0] + `"]` // Simplified
	}

	review := models.Review{
		UserID:      currentUserID,
		ProductID:   input.ProductID,
		OrderID:     input.OrderID,
		Rating:      input.Rating,
		Title:       input.Title,
		Comment:     input.Comment,
		Images:      imagesJSON,
		Videos:      videosJSON,
		IsVerified:  isVerified,
		Status:      "pending", // Requires moderation
		IsPublished: false,
	}

	if err := config.DB.Create(&review).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create review",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Review submitted successfully. It will be published after moderation.",
		"review":  review,
	})
}

// UpdateReview updates an existing review
// PUT /api/v1/reviews/:id
func UpdateReview(c *gin.Context) {
	reviewID := c.Param("id")
	
	var input ReviewInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userID, _ := c.Get("user_id")
	currentUserID := userID.(uint)

	var review models.Review
	if err := config.DB.First(&review, reviewID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Review not found",
		})
		return
	}

	// Check ownership
	if review.UserID != currentUserID {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Access denied",
		})
		return
	}

	// Update review
	review.Rating = input.Rating
	review.Title = input.Title
	review.Comment = input.Comment
	review.Status = "pending" // Requires re-moderation after edit
	review.IsPublished = false

	if err := config.DB.Save(&review).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update review",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Review updated successfully",
		"review":  review,
	})
}

// DeleteReview deletes a review
// DELETE /api/v1/reviews/:id
func DeleteReview(c *gin.Context) {
	reviewID := c.Param("id")

	userID, _ := c.Get("user_id")
	currentUserID := userID.(uint)
	
	user, _ := c.Get("user")
	currentUser := user.(models.User)

	var review models.Review
	if err := config.DB.First(&review, reviewID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Review not found",
		})
		return
	}

	// Check ownership or admin
	if review.UserID != currentUserID && currentUser.Role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Access denied",
		})
		return
	}

	if err := config.DB.Delete(&review).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete review",
		})
		return
	}

	// Update product's average rating
	updateProductRating(review.ProductID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Review deleted successfully",
	})
}

// ModerateReview approves or rejects a review (Admin only)
// POST /api/v1/reviews/:id/moderate
func ModerateReview(c *gin.Context) {
	reviewID := c.Param("id")
	
	var input struct {
		Status string `json:"status" binding:"required,oneof=approved rejected"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userID, _ := c.Get("user_id")
	adminID := userID.(uint)

	var review models.Review
	if err := config.DB.First(&review, reviewID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Review not found",
		})
		return
	}

	review.Status = input.Status
	review.IsPublished = (input.Status == "approved")
	review.ModeratedBy = &adminID

	if err := config.DB.Save(&review).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to moderate review",
		})
		return
	}

	// Update product's average rating if approved
	if review.IsPublished {
		updateProductRating(review.ProductID)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Review moderated successfully",
		"review":  review,
	})
}

// VoteReview marks a review as helpful or not
// POST /api/v1/reviews/:id/vote
func VoteReview(c *gin.Context) {
	reviewID := c.Param("id")
	
	var input struct {
		Helpful bool `json:"helpful"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	var review models.Review
	if err := config.DB.First(&review, reviewID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Review not found",
		})
		return
	}

	if input.Helpful {
		review.HelpfulCount++
	} else {
		review.UnhelpfulCount++
	}

	if err := config.DB.Save(&review).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update vote",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Vote recorded successfully",
		"review":  review,
	})
}

// Helper function to update product's average rating
func updateProductRating(productID uint) {
	var avgRating float64
	var reviewCount int64

	config.DB.Model(&models.Review{}).
		Where("product_id = ? AND is_published = ?", productID, true).
		Count(&reviewCount)

	config.DB.Model(&models.Review{}).
		Where("product_id = ? AND is_published = ?", productID, true).
		Select("COALESCE(AVG(rating), 0)").
		Scan(&avgRating)

	config.DB.Model(&models.Product{}).
		Where("id = ?", productID).
		Updates(map[string]interface{}{
			"average_rating": avgRating,
			"review_count":   reviewCount,
		})
}