package models

import "time"

type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Email        string    `gorm:"uniqueIndex;size:255" json:"email"`
	PasswordHash string    `gorm:"size:255" json:"-"`
	GoogleID     string    `gorm:"size:255" json:"google_id,omitempty"`
	CreatedAt    time.Time `json:"created_at"`

	Subscriptions []Subscription `json:"-"`
	EmailAccounts []EmailAccount `json:"-"`
}

type Subscription struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	UserID          uint      `gorm:"index" json:"user_id"`
	ServiceName     string    `gorm:"size:255" json:"service_name"`
	Price           float64   `json:"price"`
	Currency        string    `gorm:"size:16" json:"currency"`
	Category        string    `gorm:"size:64" json:"category"`
	BillingPeriod   string    `gorm:"size:32" json:"billing_period"` // monthly, yearly и т.п.
	NextPaymentDate time.Time `json:"next_payment_date"`
	CreatedAt       time.Time `json:"created_at"`
}

type PasswordResetCode struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	Code      string    `gorm:"size:6" json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

type EmailAccount struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"index" json:"user_id"`
	Provider     string    `gorm:"size:64" json:"provider"`
	AccessToken  string    `gorm:"size:512" json:"access_token"`
	RefreshToken string    `gorm:"size:512" json:"refresh_token"`
	CreatedAt    time.Time `json:"created_at"`
}

