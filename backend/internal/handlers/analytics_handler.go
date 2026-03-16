package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/example/subscription-monitor/internal/analytics"
)

type AnalyticsHandler struct {
	db *gorm.DB
}

func NewAnalyticsHandler(db *gorm.DB) *AnalyticsHandler {
	return &AnalyticsHandler{db: db}
}

func (h *AnalyticsHandler) Monthly(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	res, err := analytics.CalculateMonthly(h.db, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось посчитать аналитику"})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *AnalyticsHandler) Year(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	total, err := analytics.CalculateYearTotal(h.db, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось посчитать аналитику"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"year_total": total})
}

func (h *AnalyticsHandler) ByCategories(c *gin.Context) {
	userID := c.MustGet("user_id").(uint)
	res, err := analytics.CalculateByCategory(h.db, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось посчитать аналитику"})
		return
	}
	c.JSON(http.StatusOK, res)
}

