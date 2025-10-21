package routes

import (
	"net/http"
	"laundry-backend/config"
	"laundry-backend/models"
	"github.com/gin-gonic/gin"
)

func GetOrders(c *gin.Context) {
	user, _ := c.MustGet("user").(models.User)
	var orders []models.Order
	config.DB.Where("user_id = ?", user.ID).Preload("Service").Find(&orders)
	c.JSON(http.StatusOK, orders)
}

func CreateOrder(c *gin.Context) {
	user, _ := c.MustGet("user").(models.User)
	var input struct {
		ServiceID uint `json:"service_id" binding:"required"`
		Quantity  int  `json:"quantity" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	var service models.Service
	if err := config.DB.First(&service, input.ServiceID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Service not found"})
		return
	}

	totalPrice := float64(input.Quantity) * service.Price
	order := models.Order{
		UserID:      user.ID,
		ServiceID:   input.ServiceID,
		Quantity:    input.Quantity,
		TotalPrice:  totalPrice,
		Status:      "pending",
	}

	config.DB.Create(&order)
	c.JSON(http.StatusCreated, order)
}

func UpdateOrder(c *gin.Context) {
	id := c.Param("id")
	var order models.Order

	if err := config.DB.First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	var input struct {
		Status string `json:"status" binding:"required,oneof=pending processing completed cancelled"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status. Use: pending, processing, completed, or cancelled"})
		return
	}

	order.Status = input.Status
	config.DB.Save(&order)
	c.JSON(http.StatusOK, order)
}

func DeleteOrder(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&models.Order{}, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Order deleted successfully"})
}