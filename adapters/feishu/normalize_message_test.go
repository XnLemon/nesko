package feishu

import (
	"testing"

	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
)

func strPtr(v string) *string { return &v }

func TestNormalizeMessageExtractsReplyToMessageID(t *testing.T) {
	event := &larkim.P2MessageReceiveV1{
		Event: &larkim.P2MessageReceiveV1Data{
			Sender: &larkim.EventSender{
				SenderType: strPtr("user"),
				SenderId:   &larkim.UserId{OpenId: strPtr("ou_user")},
			},
			Message: &larkim.EventMessage{
				MessageId:   strPtr("om_child"),
				ParentId:    strPtr("om_parent"),
				RootId:      strPtr("om_root"),
				ChatId:      strPtr("oc_chat"),
				ChatType:    strPtr("group"),
				MessageType: strPtr("text"),
				Content:     strPtr(`{"text":"@_user_1 批准"}`),
				Mentions: []*larkim.MentionEvent{
					{
						Key: strPtr("@_user_1"),
						Id:  &larkim.UserId{OpenId: strPtr("ou_bot")},
					},
				},
			},
		},
	}

	req, ok := normalizeMessage(event, GatewayConfig{BotOpenID: "ou_bot"})
	if !ok {
		t.Fatal("expected message to be normalized")
	}
	if req.ReplyToMessageID != "om_parent" {
		t.Fatalf("expected ReplyToMessageID om_parent, got %q", req.ReplyToMessageID)
	}
	if req.Text != "批准" {
		t.Fatalf("expected text 批准, got %q", req.Text)
	}
}
