package real

import (
	"context"
	"crypto/tls"
	"fmt"
	"strconv"

	"gopkg.in/gomail.v2"
)

type MailRealDriver struct {
	host     string
	port     int
	user     string
	pass     string
	fromName string
}

func NewMailRealDriver(host, portStr, user, pass, fromName string) *MailRealDriver {
	port, _ := strconv.Atoi(portStr)
	if port == 0 {
		port = 465
	}
	return &MailRealDriver{
		host:     host,
		port:     port,
		user:     user,
		pass:     pass,
		fromName: fromName,
	}
}

func (d *MailRealDriver) SendEmail(ctx context.Context, to string, subject string, htmlBody string) error {
	if d.user == "" || d.pass == "" {
		return fmt.Errorf("email sender credentials not configured")
	}

	m := gomail.NewMessage()
	m.SetHeader("From", m.FormatAddress(d.user, d.fromName))
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/html", htmlBody)

	dialer := gomail.NewDialer(d.host, d.port, d.user, d.pass)
	dialer.TLSConfig = &tls.Config{InsecureSkipVerify: true}

	return dialer.DialAndSend(m)
}
