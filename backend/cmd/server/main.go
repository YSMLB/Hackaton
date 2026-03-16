package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/example/subscription-monitor/internal/config"
	"github.com/example/subscription-monitor/internal/database"
	"github.com/example/subscription-monitor/internal/handlers"
	"github.com/example/subscription-monitor/internal/middleware"
	"github.com/example/subscription-monitor/internal/notifications"
)

func main() {
	// Загружаем переменные окружения из .env (если файл есть)
	_ = godotenv.Load()

	// Инициализация конфигурации
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Подключение к базе данных
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// Запускаем миграции моделей
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	// Создаём основной роутер Gin
	router := gin.Default()

	// Подключаем middleware для CORS и аутентификации
	router.Use(middleware.CORSMiddleware())

	// Регистрируем HTTP-маршруты
	handlers.RegisterRoutes(router, db, cfg)

	// Запускаем планировщик уведомлений
	notifications.StartScheduler(db, cfg)

	// Запускаем HTTP-сервер
	if err := router.Run(":" + cfg.HTTPPort); err != nil {
		log.Fatalf("failed to run http server: %v", err)
	}
}

