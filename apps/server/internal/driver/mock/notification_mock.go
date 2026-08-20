package mock

import (
	"context"
	"fmt"
	"sync"
	"time"

	"idc_console/internal/driver/contract"
)

type CapturedNotification struct {
	Type      string                    `json:"type"` // "lark", "email"
	Title     string                    `json:"title"`
	Content   string                    `json:"content"`
	Recipient string                    `json:"recipient"`
	CreatedAt time.Time                 `json:"created_at"`
	Payload   *contract.NotificationMessage `json:"payload,omitempty"`
}

type MockNotificationDriver struct {
	mu       sync.RWMutex
	captured []CapturedNotification
}

var GlobalMockNotificationSandbox = &MockNotificationDriver{
	captured: make([]CapturedNotification, 0),
}

func NewMockNotificationDriver() *MockNotificationDriver {
	return GlobalMockNotificationSandbox
}

func (d *MockNotificationDriver) SendLarkCard(ctx context.Context, msg *contract.NotificationMessage) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	entry := CapturedNotification{
		Type:      "lark",
		Title:     msg.Title,
		Content:   msg.Content,
		Recipient: "飞书演示群机器人",
		CreatedAt: time.Now(),
		Payload:   msg,
	}
	d.captured = append([]CapturedNotification{entry}, d.captured...)
	if len(d.captured) > 50 {
		d.captured = d.captured[:50]
	}
	fmt.Printf("[Mock Lark] 成功捕获飞书卡片消息: %s - %s\n", msg.Title, msg.Content)
	return nil
}

func (d *MockNotificationDriver) SendEmail(ctx context.Context, to string, subject string, htmlBody string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	entry := CapturedNotification{
		Type:      "email",
		Title:     subject,
		Content:   htmlBody,
		Recipient: to,
		CreatedAt: time.Now(),
	}
	d.captured = append([]CapturedNotification{entry}, d.captured...)
	if len(d.captured) > 50 {
		d.captured = d.captured[:50]
	}
	fmt.Printf("[Mock Email] 成功捕获邮件: 发送给 %s, 主题: %s\n", to, subject)
	return nil
}

func (d *MockNotificationDriver) GetCaptured() []CapturedNotification {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.captured
}
