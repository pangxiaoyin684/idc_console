package driver

import (
	"context"
	"idc_console/internal/config"
	"idc_console/internal/driver/contract"
	"idc_console/internal/driver/mock"
	"idc_console/internal/driver/real"
)

type DriverFactory struct {
	cfg *config.Config
}

func NewDriverFactory(cfg *config.Config) *DriverFactory {
	return &DriverFactory{cfg: cfg}
}

func (f *DriverFactory) GetAppMode() string {
	if f.cfg == nil {
		return "mock"
	}
	return f.cfg.AppMode
}

// GetHypervisorDriver 动态获取虚拟化驱动 (自动适配 Mock 与 Real)
func (f *DriverFactory) GetHypervisorDriver(nodeType, endpoint, secret string) contract.HypervisorDriver {
	if f.cfg.AppMode == "mock" {
		return mock.NewPVEMockDriver()
	}

	drv, err := real.NewPVERealDriver(endpoint, "root@pam", secret, "pve")
	if err != nil {
		return mock.NewPVEMockDriver()
	}
	return drv
}

// GetNotificationDriver 动态获取通知驱动
func (f *DriverFactory) GetNotificationDriver(larkAppID, larkAppSecret, larkWebhook, smtpHost, smtpPort, smtpUser, smtpPass, fromName string) contract.NotificationDriver {
	if f.cfg.AppMode == "mock" {
		return mock.NewMockNotificationDriver()
	}

	// 真实模式组合
	return &compositeRealNotificationDriver{
		lark: real.NewLarkRealDriver(larkAppID, larkAppSecret, larkWebhook),
		mail: real.NewMailRealDriver(smtpHost, smtpPort, smtpUser, smtpPass, fromName),
	}
}

type compositeRealNotificationDriver struct {
	lark *real.LarkRealDriver
	mail *real.MailRealDriver
}

func (c *compositeRealNotificationDriver) SendLarkCard(ctx context.Context, msg *contract.NotificationMessage) error {
	return c.lark.SendLarkCard(ctx, msg)
}

func (c *compositeRealNotificationDriver) SendEmail(ctx context.Context, to string, subject string, htmlBody string) error {
	return c.mail.SendEmail(ctx, to, subject, htmlBody)
}
