package controllers

import (
	"ecommerce-backend/models"

	"github.com/gin-gonic/gin"
)

type AddToCartInput struct {
	ProductID uint `json:"product_id" binding:"required"`
	VariantID uint `json:"variant_id,omitempty"`
	Quantity  int  `json:"quantity" binding:"required,gt=0"`
}

type UpdateCartItemInput struct {
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

func GetCart(c *gin.Context) {
	userID, _ := c.Get("user_id")
	currentUserID := userID.(uint)

	var cart models.Cart
}