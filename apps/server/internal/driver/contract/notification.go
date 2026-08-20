package contract

import "context"

type NotificationMessage struct {
	Title       string            `json:"title"`
	Content     string            `json:"content"`
	Level       string            `json:"level"` // "info", "warning", "critical"
	TargetURL   string            `json:"target_url"`
	Metadata    map[string]string `json:"metadata"`
}

type NotificationDriver interface {
	SendLarkCard(ctx context.Context, msg *NotificationMessage) error
	SendEmail(ctx context.Context, to string, subject string, htmlBody string) error
}
