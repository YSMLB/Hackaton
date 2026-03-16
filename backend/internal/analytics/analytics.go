package analytics

import (
	"time"

	"gorm.io/gorm"

	"github.com/example/subscription-monitor/internal/models"
)

type MonthlySpending struct {
	Month  string  `json:"month"`
	Amount float64 `json:"amount"`
}

type CategorySpending struct {
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
}

// CalculateMonthly рассчитывает общие траты по месяцам за последний год.
func CalculateMonthly(db *gorm.DB, userID uint) ([]MonthlySpending, error) {
	var subs []models.Subscription
	if err := db.Where("user_id = ?", userID).Find(&subs).Error; err != nil {
		return nil, err
	}

	now := time.Now()
	start := now.AddDate(-1, 0, 0)
	result := map[string]float64{}

	for _, s := range subs {
		if s.NextPaymentDate.Before(start) || s.NextPaymentDate.After(now) {
			continue
		}
		key := s.NextPaymentDate.Format("2006-01")
		result[key] += s.Price
	}

	var out []MonthlySpending
	for k, v := range result {
		out = append(out, MonthlySpending{Month: k, Amount: v})
	}
	return out, nil
}

// CalculateYearTotal возвращает сумму трат за год на основе подписок.
func CalculateYearTotal(db *gorm.DB, userID uint) (float64, error) {
	var subs []models.Subscription
	if err := db.Where("user_id = ?", userID).Find(&subs).Error; err != nil {
		return 0, err
	}

	var total float64
	for _, s := range subs {
		switch s.BillingPeriod {
		case "monthly":
			total += s.Price * 12
		case "yearly":
			total += s.Price
		default:
			total += s.Price
		}
	}
	return total, nil
}

// CalculateByCategory группирует траты по категориям.
func CalculateByCategory(db *gorm.DB, userID uint) ([]CategorySpending, error) {
	var subs []models.Subscription
	if err := db.Where("user_id = ?", userID).Find(&subs).Error; err != nil {
		return nil, err
	}

	result := map[string]float64{}
	for _, s := range subs {
		result[s.Category] += s.Price
	}

	var out []CategorySpending
	for k, v := range result {
		out = append(out, CategorySpending{Category: k, Amount: v})
	}
	return out, nil
}

