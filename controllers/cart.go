package controllers

import (
	"ecommerce-backend/config"
	"ecommerce-backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// AddToCartInput defines the structure for adding items to cart
type AddToCartInput struct {
	ProductID uint `json:"product_id" binding:"required"`
	VariantID uint `json:"variant_id,omitempty"` // Optional: specific variant
	Quantity  int  `json:"quantity" binding:"required,gt=0"`
}

// UpdateCartItemInput defines the structure for updating cart items
type UpdateCartItemInput struct {
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

// GetCart returns the current user's cart
// GET /api/v1/cart
func GetCart(c *gin.Context) {
	userID, _ := c.Get("user_id")
	currentUserID := userID.(uint)

	var cart models.Cart
	
	// Find or create cart for user
	err := config.DB.Where("user_id = ?", currentUserID).
		Preload("Items.Product").
		Preload("Items.Variant").
		Preload("Coupon").
		First(&cart).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			// Create new cart
			cart = models.Cart{
				UserID:   currentUserID,
				IsActive: true,
			}
			if err := config.DB.Create(&cart).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Failed to create cart",
				})
				return
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to fetch cart",
			})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"cart": cart,
	})
}

// AddToCart adds an item to the cart
// POST /api/v1/cart/items
func AddToCart(c *gin.Context) {
	var input AddToCartInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userID, _ := c.Get("user_id")
	currentUserID := userID.(uint)

	// Find or create cart
	var cart models.Cart
	err := config.DB.Where("user_id = ?", currentUserID).First(&cart).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			cart = models.Cart{
				UserID:   currentUserID,
				IsActive: true,
			}
			if err := config.DB.Create(&cart).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Failed to create cart",
				})
				return
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to access cart",
			})
			return
		}
	}

	// Get product/variant details and check stock
	var price float64
	var availableStock int
	
	if input.VariantID > 0 {
		// Using variant
		var variant models.ProductVariant
		if err := config.DB.First(&variant, input.VariantID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Variant not found",
			})
			return
		}
		
		if !variant.IsActive {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Variant is not available",
			})
			return
		}
		
		price = variant.Price
		availableStock = variant.Stock
	} else {
		// Using base product
		var product models.Product
		if err := config.DB.First(&product, input.ProductID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Product not found",
			})
			return
		}
		
		if !product.IsActive {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Product is not available",
			})
			return
		}
		
		price = product.Price
		availableStock = product.Stock
	}

	// Check stock availability
	if availableStock < input.Quantity {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Insufficient stock available",
		})
		return
	}

	// Check if item already in cart
	var existingItem models.CartItem
	query := config.DB.Where("cart_id = ? AND product_id = ?", cart.ID, input.ProductID)
	if input.VariantID > 0 {
		query = query.Where("variant_id = ?", input.VariantID)
	}
	
	err = query.First(&existingItem).Error
	
	if err == nil {
		// Item exists, update quantity
		existingItem.Quantity += input.Quantity
		existingItem.SubTotal = float64(existingItem.Quantity) * existingItem.Price
		existingItem.FinalPrice = existingItem.SubTotal - existingItem.DiscountAmount
		
		if err := config.DB.Save(&existingItem).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to update cart item",
			})
			return
		}
	} else {
		// Create new cart item
		cartItem := models.CartItem{
			CartID:    cart.ID,
			ProductID: input.ProductID,
			Quantity:  input.Quantity,
			Price:     price,
			SubTotal:  float64(input.Quantity) * price,
		}
		
		if input.VariantID > 0 {
			cartItem.VariantID = &input.VariantID
		}
		
		cartItem.FinalPrice = cartItem.SubTotal
		
		if err := config.DB.Create(&cartItem).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to add item to cart",
			})
			return
		}
	}

	// Recalculate cart totals
	updateCartTotals(cart.ID)

	// Fetch updated cart
	config.DB.Preload("Items.Product").
		Preload("Items.Variant").
		First(&cart, cart.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Item added to cart",
		"cart":    cart,
	})
}

// UpdateCartItem updates the quantity of a cart item
// PUT /api/v1/cart/items/:id
func UpdateCartItem(c *gin.Context) {
	itemID := c.Param("id")
	
	var input UpdateCartItemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userID, _ := c.Get("user_id")
	currentUserID := userID.(uint)

	// Find cart item and verify ownership
	var cartItem models.CartItem
	if err := config.DB.Preload("Cart").First(&cartItem, itemID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Cart item not found",
		})
		return
	}

	if cartItem.Cart.UserID != currentUserID {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Access denied",
		})
		return
	}

	// Check stock availability
	var availableStock int
	if cartItem.VariantID != nil {
		var variant models.ProductVariant
		config.DB.First(&variant, *cartItem.VariantID)
		availableStock = variant.Stock
	} else {
		var product models.Product
		config.DB.First(&product, cartItem.ProductID)
		availableStock = product.Stock
	}

	if availableStock < input.Quantity {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Insufficient stock available",
		})
		return
	}

	// Update quantity
	cartItem.Quantity = input.Quantity
	cartItem.SubTotal = float64(cartItem.Quantity) * cartItem.Price
	cartItem.FinalPrice = cartItem.SubTotal - cartItem.DiscountAmount

	if err := config.DB.Save(&cartItem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update cart item",
		})
		return
	}

	// Recalculate cart totals
	updateCartTotals(cartItem.CartID)

	c.JSON(http.StatusOK, gin.H{
		"message":   "Cart item updated",
		"cart_item": cartItem,
	})
}

// RemoveFromCart removes an item from the cart
// DELETE /api/v1/cart/items/:id
func RemoveFromCart(c *gin.Context) {
	itemID := c.Param("id")

	userID, _ := c.Get("user_id")
	currentUserID := userID.(uint)

	// Find cart item and verify ownership
	var cartItem models.CartItem
	if err := config.DB.Preload("Cart").First(&cartItem, itemID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Cart item not found",
		})
		return
	}

	if cartItem.Cart.UserID != currentUserID {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Access denied",
		})
		return
	}

	cartID := cartItem.CartID

	// Delete cart item
	if err := config.DB.Delete(&cartItem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to remove item",
		})
		return
	}

	// Recalculate cart totals
	updateCartTotals(cartID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Item removed from cart",
	})
}

// ClearCart removes all items from the cart
// DELETE /api/v1/cart
func ClearCart(c *gin.Context) {
	userID, _ := c.Get("user_id")
	currentUserID := userID.(uint)

	var cart models.Cart
	if err := config.DB.Where("user_id = ?", currentUserID).First(&cart).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Cart not found",
		})
		return
	}

	// Delete all cart items
	if err := config.DB.Where("cart_id = ?", cart.ID).Delete(&models.CartItem{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to clear cart",
		})
		return
	}

	// Reset cart totals
	cart.SubTotal = 0
	cart.TaxAmount = 0
	cart.ShippingAmount = 0
	cart.DiscountAmount = 0
	cart.TotalAmount = 0
	config.DB.Save(&cart)

	c.JSON(http.StatusOK, gin.H{
		"message": "Cart cleared successfully",
	})
}

// ApplyCoupon applies a coupon code to the cart
// POST /api/v1/cart/apply-coupon
func ApplyCoupon(c *gin.Context) {
	var input struct {
		CouponCode string `json:"coupon_code" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userID, _ := c.Get("user_id")
	currentUserID := userID.(uint)

	// Find cart
	var cart models.Cart
	if err := config.DB.Where("user_id = ?", currentUserID).First(&cart).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Cart not found",
		})
		return
	}

	// Find coupon
	var coupon models.Coupon
	if err := config.DB.Where("code = ? AND is_active = ?", input.CouponCode, true).First(&coupon).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Invalid coupon code",
		})
		return
	}

	// Validate coupon (basic validation - can be enhanced)
	if coupon.UsageLimit > 0 && coupon.CurrentUsage >= coupon.UsageLimit {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Coupon usage limit reached",
		})
		return
	}

	if coupon.MinPurchase > 0 && cart.SubTotal < coupon.MinPurchase {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Minimum purchase amount not met",
		})
		return
	}

	// Apply coupon
	cart.CouponCode = &input.CouponCode
	cart.CouponID = &coupon.ID
	
	// Recalculate with coupon
	updateCartTotals(cart.ID)

	// Fetch updated cart
	config.DB.Preload("Items").Preload("Coupon").First(&cart, cart.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Coupon applied successfully",
		"cart":    cart,
	})
}

// Helper function to recalculate cart totals
func updateCartTotals(cartID uint) {
	var cart models.Cart
	config.DB.Preload("Items").Preload("Coupon").First(&cart, cartID)

	// Calculate subtotal
	var subtotal float64
	for _, item := range cart.Items {
		subtotal += item.FinalPrice
	}
	cart.SubTotal = subtotal

	// Apply coupon discount
	cart.DiscountAmount = 0
	if cart.Coupon != nil {
		if cart.Coupon.DiscountType == "percentage" {
			discount := (subtotal * cart.Coupon.DiscountValue) / 100
			if cart.Coupon.MaxDiscount > 0 && discount > cart.Coupon.MaxDiscount {
				discount = cart.Coupon.MaxDiscount
			}
			cart.DiscountAmount = discount
		} else if cart.Coupon.DiscountType == "fixed" {
			cart.DiscountAmount = cart.Coupon.DiscountValue
		}
	}

	// Calculate tax (example: 8.5% - should be configurable)
	cart.TaxAmount = (subtotal - cart.DiscountAmount) * 0.085

	// Shipping (example: flat $15 - should be calculated based on location/weight)
	if cart.Coupon != nil && cart.Coupon.DiscountType == "free_shipping" {
		cart.ShippingAmount = 0
	} else {
		cart.ShippingAmount = 15.0
	}

	// Total
	cart.TotalAmount = subtotal - cart.DiscountAmount + cart.TaxAmount + cart.ShippingAmount

	config.DB.Save(&cart)
}