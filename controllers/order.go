package controllers

import (
	"ecommerce-backend/config"
	"ecommerce-backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type OrderItemInput struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,gt=0"`
}

type CreateOrderInput struct {
	Items           []OrderItemInput `json:"items" binding:"required,min=1"`
	ShippingAddress string           `json:"shipping_address" binding:"required"`
	PaymentMethod   string           `json:"payment_method" binding:"required"`
}

func CreateOrder(c *gin.Context) {
	var input CreateOrderInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userID, _ := c.Get("user_id")
	currentUserID := userID.(uint)

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var totalAmount float64
		var orderItems []models.OrderItem

		for _, item := range input.Items {
			var product models.Product
			if err := tx.First(&product, item.ProductID).Error; err != nil {
				return err
			}

			if product.Stock < item.Quantity {
				return gorm.ErrInvalidData
			}

			itemTotal := product.Price * float64(item.Quantity)
			totalAmount += itemTotal

			product.Stock -= item.Quantity

			if err := tx.Save(&product).Error; err != nil {
				return err
			}

			orderItem := models.OrderItem{
				ProductID:       product.ID,
				Quantity:        item.Quantity,
				Price:           product.Price,
				SubTotal:        product.Price * float64(item.Quantity),
				FulfillmentStatus: "pending",
				VariantSnapshot: datatypes.JSON([]byte("{}")),  // empty JSON object
				ProductSnapshot: datatypes.JSON([]byte("{}")),  // empty JSON object
				FinalPrice:      product.Price * float64(item.Quantity), // if no discount/tax
			}
			orderItems = append(orderItems, orderItem)
		}

		order := models.Order{
			UserID: currentUserID,
			TotalAmount: totalAmount,
			Status: "pending",
			ShippingAddress: input.ShippingAddress,
			PaymentMethod: input.PaymentMethod,
		}

		if err := tx.Create(&order).Error; err != nil {
			return err
		}

		for i := range orderItems {
			orderItems[i].OrderID = order.ID
			if err := tx.Create(&orderItems[i]).Error; err != nil {
				return err
			}
		}

		if err := tx.Preload("OrderItems.Product").First(&order, order.ID).Error; err != nil {
			return err;
		}

		c.JSON(http.StatusCreated, gin.H{
			"message": "Order created successfully",
			"order": order,
		})

		return nil
	})

	if err != nil {
		if err == gorm.ErrInvalidData {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Insufficient stock for one or more items",
			})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to create order",
			})
		}
		return
	}
}

func GetMyOrders(c *gin.Context) {
	userID, _ := c.Get("user_id")
	currentUserID := userID.(uint)

	var orders []models.Order

	if err := config.DB.
		Preload("OrderItems.Product").
		Where("user_id = ?", currentUserID).
		Order("created_at DESC").
		Find(&orders).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch orders",
			})
			return
		}

	c.JSON(http.StatusOK, gin.H{
		"orders": orders,
	})
}

func GetOrder(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")
	currentUserID := userID.(uint)

	var order models.Order

	if err := config.DB.
		Preload("OrderItems.Product").
		Preload("User").
		First(&order, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{
			"error": "Order not found",
			})
			return
		}

	user, _ := c.Get("user")
	currentUser := user.(models.User)

	if order.UserID != currentUserID && currentUser.Role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Access denied",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"order": order,
	})
}

func GetAllOrders(c *gin.Context) {
	var orders []models.Order

	if err := config.DB.
		Preload("OrderItems.Product").
		Preload("User").
		Order("created_at DESC").
		Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch orders",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"orders": orders,
	})
}

func UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")

	var input struct {
		Status         string `json:"status" binding:"required,oneof=pending processing shipped delivered cancelled"`
		TrackingNumber string `json:"tracking_number"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	var order models.Order
	if err := config.DB.First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Order not found",
		})
		return
	}

	order.Status = input.Status
	if input.TrackingNumber != "" {
		order.TrackingNumber = input.TrackingNumber
	}

	if err := config.DB.Save(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update order",
		})
		return
	}

	config.DB.Preload("OrderItems.Product").Preload("User").First(&order, id)

	c.JSON(http.StatusOK, gin.H{
		"message": "Order status updated successfully",
		"order":   order,
	})
}

func CancelOrder(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")
	currentUserID := userID.(uint)

	var order models.Order
	if err := config.DB.Preload("OrderItems.Product").First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Order not found",
		})
		return
	}

	if order.UserID != currentUserID {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "Access denied",
		})
		return
	}

	if order.Status != "pending" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Only pending orders can be cancelled",
		})
		return
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range order.OrderItems {
			var product models.Product
			if err := tx.First(&product, item.ProductID).Error; err != nil {
				return err
			}
			product.Stock += item.Quantity
			if err := tx.Save(&product).Error; err != nil {
				return err
			} 
		}
		
		order.Status = "cancelled"
		return tx.Save(&order).Error
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to cancel order",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Order cancelled successfully",
		"order":   order,
	})
}