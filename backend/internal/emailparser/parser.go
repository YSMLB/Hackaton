package emailparser

import (
	"io"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
	"github.com/emersion/go-message/mail"
	"gorm.io/gorm"

	"github.com/example/subscription-monitor/internal/config"
	"github.com/example/subscription-monitor/internal/models"
)

var keywords = []string{
	"subscription",
	"receipt",
	"invoice",
	"payment",
	"списание",
	"чек",
}

var priceRegexp = regexp.MustCompile(`([0-9]+([.,][0-9]+)?)`)

// ScanInboxForSubscriptions подключается к IMAP и пытается найти письма с подписками.
// Для простоты демо предполагаем, что в EmailAccount.AccessToken хранится пароль от почты.
func ScanInboxForSubscriptions(db *gorm.DB, cfg *config.Config, account models.EmailAccount, user models.User) error {
	addr := cfg.IMAPHost + ":" + strconv.Itoa(cfg.IMAPPort)

	c, err := client.DialTLS(addr, nil)
	if err != nil {
		log.Printf("не удалось подключиться к IMAP: %v", err)
		return err
	}
	defer c.Logout()

	if err := c.Login(user.Email, account.AccessToken); err != nil {
		log.Printf("не удалось залогиниться в IMAP: %v", err)
		return err
	}

	mbox, err := c.Select("INBOX", false)
	if err != nil {
		return err
	}

	if mbox.Messages == 0 {
		return nil
	}

	seqset := new(imap.SeqSet)
	from := uint32(1)
	to := mbox.Messages
	seqset.AddRange(from, to)

	items := []imap.FetchItem{imap.FetchEnvelope, imap.FetchBody}
	messages := make(chan *imap.Message, 10)
	done := make(chan error, 1)
	go func() {
		done <- c.Fetch(seqset, items, messages)
	}()

	for msg := range messages {
		if msg == nil || msg.Envelope == nil {
			continue
		}

		subject := msg.Envelope.Subject
		if !containsKeyword(subject) {
			continue
		}

		for _, literal := range msg.Body {
			reader, err := mail.CreateReader(literal)
			if err != nil {
				continue
			}

			for {
				p, err := reader.NextPart()
				if err != nil {
					break
				}

				switch h := p.Header.(type) {
				case *mail.InlineHeader:
					bodyBytes, _ := io.ReadAll(p.Body)
					text := string(bodyBytes)
					if containsKeyword(text) {
						service, price := extractInfo(text)
						if service != "" && price > 0 {
							sub := models.Subscription{
								UserID:          user.ID,
								ServiceName:     service,
								Price:           price,
								Currency:        "USD",
								Category:        "auto",
								BillingPeriod:   "monthly",
								NextPaymentDate: time.Now().AddDate(0, 1, 0),
							}
							_ = db.Create(&sub).Error
						}
					}
				default:
					_ = h
				}
			}
		}
	}

	return <-done
}

func containsKeyword(text string) bool {
	lower := strings.ToLower(text)
	for _, k := range keywords {
		if strings.Contains(lower, strings.ToLower(k)) {
			return true
		}
	}
	return false
}

func extractInfo(text string) (string, float64) {
	// Упрощённая логика: название сервиса — первое слово, цена — первое число.
	lines := strings.Split(text, "\n")
	if len(lines) == 0 {
		return "", 0
	}
	service := strings.TrimSpace(strings.Split(lines[0], " ")[0])

	m := priceRegexp.FindStringSubmatch(text)
	if len(m) == 0 {
		return service, 0
	}
	priceStr := strings.ReplaceAll(m[1], ",", ".")
	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		return service, 0
	}
	return service, price
}

