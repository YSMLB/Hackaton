package notifications

import (
	"log"

	robfigcron "github.com/robfig/cron/v3"
	"gorm.io/gorm"

	"github.com/example/subscription-monitor/internal/config"
	"github.com/example/subscription-monitor/internal/models"
	"github.com/example/subscription-monitor/internal/repositories"
	"github.com/example/subscription-monitor/internal/services"
)

// StartScheduler запускает ежедневную проверку подписок с ближайшими платежами.
func StartScheduler(db *gorm.DB, cfg *config.Config) {
	c := robfigcron.New()

	_, err := c.AddFunc("@daily", func() {
		log.Println("running daily subscription notification job")

		subRepo := repositories.NewSubscriptionRepository(db)

		subs, err := subRepo.FindDueWithin(3)
		if err != nil {
			log.Printf("failed to find due subscriptions: %v", err)
			return
		}

		for _, s := range subs {
			var user models.User
			if err := db.First(&user, s.UserID).Error; err != nil {
				continue
			}

			body := "Скоро будет списание по подписке: " + s.ServiceName
			if err := services.SendEmail(cfg, user.Email, "Напоминание о подписке", body); err != nil {
				log.Printf("failed to send email: %v", err)
			}
		}
	})

	if err != nil {
		log.Printf("failed to start cron: %v", err)
		return
	}

	c.Start()
}