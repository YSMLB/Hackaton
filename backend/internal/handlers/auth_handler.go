package handlers

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/example/subscription-monitor/internal/auth"
	"github.com/example/subscription-monitor/internal/config"
	"github.com/example/subscription-monitor/internal/models"
	"github.com/example/subscription-monitor/internal/repositories"
	"github.com/example/subscription-monitor/internal/services"
)

type AuthHandler struct {
	db        *gorm.DB
	cfg       *config.Config
	users     *repositories.UserRepository
	resetRepo *repositories.PasswordResetRepository
}

func NewAuthHandler(db *gorm.DB, cfg *config.Config, users *repositories.UserRepository, resetRepo *repositories.PasswordResetRepository) *AuthHandler {
	rand.Seed(time.Now().UnixNano())
	return &AuthHandler{db: db, cfg: cfg, users: users, resetRepo: resetRepo}
}

type registerRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректные данные"})
		return
	}

	_, err := h.users.FindByEmail(req.Email)
	if err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "пользователь уже существует"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка сервера"})
		return
	}

	user := &models.User{
		Email:        req.Email,
		PasswordHash: string(hash),
	}

	if err := h.users.Create(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать пользователя"})
		return
	}

	token, err := auth.GenerateToken(h.cfg, user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать токен"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректные данные"})
		return
	}

	user, err := h.users.FindByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "неверные email или пароль"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "неверные email или пароль"})
		return
	}

	token, err := auth.GenerateToken(h.cfg, user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать токен"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

type googleRequest struct {
	Email    string `json:"email" binding:"required,email"`
	GoogleID string `json:"google_id" binding:"required"`
}

// GoogleLogin реализует упрощённый вход по Google OAuth (без полного OAuth-флоу, для хакатона).
func (h *AuthHandler) GoogleLogin(c *gin.Context) {
	var req googleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректные данные"})
		return
	}

	user, err := h.users.FindOrCreateByGoogleID(req.Email, req.GoogleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось обработать Google вход"})
		return
	}

	token, err := auth.GenerateToken(h.cfg, user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать токен"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

type forgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req forgotPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректные данные"})
		return
	}

	user, err := h.users.FindByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
		return
	}

	code := randomCode()
	reset := &models.PasswordResetCode{
		UserID:    user.ID,
		Code:      code,
		ExpiresAt: time.Now().Add(15 * time.Minute),
	}
	if err := h.resetRepo.Create(reset); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось создать код восстановления"})
		return
	}

	body := "Ваш код восстановления пароля: " + code
	if err := services.SendEmail(h.cfg, user.Email, "Восстановление пароля", body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось отправить письмо"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "code_sent"})
}

type verifyCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required,len=6"`
}

func (h *AuthHandler) VerifyCode(c *gin.Context) {
	var req verifyCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректные данные"})
		return
	}

	user, err := h.users.FindByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "пользователь не найден"})
		return
	}

	_, err = h.resetRepo.FindValid(user.ID, req.Code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "код недействителен или истёк"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "code_valid"})
}

type resetPasswordRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Code     string `json:"code" binding:"required,len=6"`
	Password string `json:"password" binding:"required,min=6"`
}

func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req resetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректные данные"})
		return
	}

	user, err := h.users.FindByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "пользователь не найден"})
		return
	}

	_, err = h.resetRepo.FindValid(user.ID, req.Code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "код недействителен или истёк"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ошибка сервера"})
		return
	}

	if err := h.db.Model(user).Update("password_hash", string(hash)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "не удалось обновить пароль"})
		return
	}

	_ = h.resetRepo.DeleteAllForUser(user.ID)

	c.JSON(http.StatusOK, gin.H{"status": "password_reset"})
}

func randomCode() string {
	n := rand.Intn(1000000)
	return fmt.Sprintf("%06d", n)
}

