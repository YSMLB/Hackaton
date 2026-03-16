package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/example/subscription-monitor/internal/models"
	"github.com/example/subscription-monitor/internal/repositories"
)

type SubscriptionHandler struct {
	db      *gorm.DB
	subRepo *repositories.SubscriptionRepository
}

func NewSubscriptionHandler(db *gorm.DB, subRepo *repositories.SubscriptionRepository) *SubscriptionHandler {
	return &SubscriptionHandler{db: db, subRepo: subRepo}
}

type subscriptionRequest struct {
	ServiceName     string  `json:"service_name" binding:"required"`
	Price           float64 `json:"price" binding:"required"`
	Currency        string  `json:"currency" binding:"required"`
	Category        string  `json:"category" binding:"required"`
	BillingPeriod   string  `json:"billing_period" binding:"required"`
	NextPaymentDate string  `json:"next_payment_date" binding:"required"` // формат YYYY-MM-DD
}

func (h *SubscriptionHandler) List(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	subs, err := h.subRepo.ListByUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось получить подписки"})
		return
	}
	c.JSON(http.StatusOK, subs)
}

func (h *SubscriptionHandler) Create(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)

	var req subscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректные данные"})
		return
	}

	date, err := time.Parse("2006-01-02", req.NextPaymentDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный формат даты"})
		return
	}

	sub := &models.Subscription{
		UserID:          userID,
		ServiceName:     req.ServiceName,
		Price:           req.Price,
		Currency:        req.Currency,
		Category:        req.Category,
		BillingPeriod:   req.BillingPeriod,
		NextPaymentDate: date,
	}

	if err := h.subRepo.Create(sub); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать подписку"})
		return
	}

	c.JSON(http.StatusOK, sub)
}

func (h *SubscriptionHandler) Update(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный id"})
		return
	}

	var req subscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректные данные"})
		return
	}

	var sub models.Subscription
	if err := h.db.Where("id = ? AND user_id = ?", id, userID).First(&sub).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "подписка не найдена"})
		return
	}

	date, err := time.Parse("2006-01-02", req.NextPaymentDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный формат даты"})
		return
	}

	sub.ServiceName = req.ServiceName
	sub.Price = req.Price
	sub.Currency = req.Currency
	sub.Category = req.Category
	sub.BillingPeriod = req.BillingPeriod
	sub.NextPaymentDate = date

	if err := h.subRepo.Update(&sub); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось обновить подписку"})
		return
	}

	c.JSON(http.StatusOK, sub)
}

func (h *SubscriptionHandler) Delete(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный id"})
		return
	}

	if err := h.subRepo.Delete(userID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось удалить подписку"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

