package repositories

import (
	"time"

	"gorm.io/gorm"

	"github.com/example/subscription-monitor/internal/models"
)

type SubscriptionRepository struct {
	db *gorm.DB
}

func NewSubscriptionRepository(db *gorm.DB) *SubscriptionRepository {
	return &SubscriptionRepository{db: db}
}

func (r *SubscriptionRepository) ListByUser(userID uint) ([]models.Subscription, error) {
	var subs []models.Subscription
	err := r.db.Where("user_id = ?", userID).Order("next_payment_date asc").Find(&subs).Error
	return subs, err
}

func (r *SubscriptionRepository) Create(sub *models.Subscription) error {
	return r.db.Create(sub).Error
}

func (r *SubscriptionRepository) Update(sub *models.Subscription) error {
	return r.db.Save(sub).Error
}

func (r *SubscriptionRepository) Delete(userID, subID uint) error {
	return r.db.Where("id = ? AND user_id = ?", subID, userID).Delete(&models.Subscription{}).Error
}

func (r *SubscriptionRepository) FindDueWithin(days int) ([]models.Subscription, error) {
	var subs []models.Subscription
	now := time.Now()
	limit := now.AddDate(0, 0, days)
	err := r.db.Where("next_payment_date BETWEEN ? AND ?", now, limit).Find(&subs).Error
	return subs, err
}

