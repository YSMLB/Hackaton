package repositories

import (
	"time"

	"gorm.io/gorm"

	"github.com/example/subscription-monitor/internal/models"
)

type PasswordResetRepository struct {
	db *gorm.DB
}

func NewPasswordResetRepository(db *gorm.DB) *PasswordResetRepository {
	return &PasswordResetRepository{db: db}
}

func (r *PasswordResetRepository) Create(code *models.PasswordResetCode) error {
	return r.db.Create(code).Error
}

func (r *PasswordResetRepository) FindValid(userID uint, code string) (*models.PasswordResetCode, error) {
	var c models.PasswordResetCode
	err := r.db.Where("user_id = ? AND code = ? AND expires_at > ?", userID, code, time.Now()).
		Order("expires_at desc").First(&c).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *PasswordResetRepository) DeleteAllForUser(userID uint) error {
	return r.db.Where("user_id = ?", userID).Delete(&models.PasswordResetCode{}).Error
}

