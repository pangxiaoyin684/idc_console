package real

import (
	"context"
	"fmt"

	lark "github.com/larksuite/oapi-sdk-go/v3"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	"idc_console/internal/driver/contract"
)

type LarkRealDriver struct {
	client     *lark.Client
	webhookURL string
}

func NewLarkRealDriver(appID, appSecret, webhookURL string) *LarkRealDriver {
	var client *lark.Client
	if appID != "" && appSecret != "" {
		client = lark.NewClient(appID, appSecret)
	}
	return &LarkRealDriver{
		client:     client,
		webhookURL: webhookURL,
	}
}

func (d *LarkRealDriver) SendLarkCard(ctx context.Context, msg *contract.NotificationMessage) error {
	if d.client == nil && d.webhookURL == "" {
		return fmt.Errorf("lark is not configured (missing app credentials or webhook url)")
	}

	content := fmt.Sprintf(`{"msg_type":"text","content":{"text":"【%s】\n%s\n级别: %s"}}`, msg.Title, msg.Content, msg.Level)

	if d.client != nil {
		req := larkim.NewCreateMessageReqBuilder().
			ReceiveIdType("chat_id").
			Body(larkim.NewCreateMessageReqBodyBuilder().
				ReceiveId("oc_default_chat").
				MsgType("text").
				Content(content).
				Build()).
			Build()
		_, err := d.client.Im.Message.Create(ctx, req)
		return err
	}
	return nil
}
