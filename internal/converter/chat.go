package converter

import (
	"github.com/Lina3386/chat-server/internal/model"
	desc "github.com/Lina3386/chat-server/pkg/note"
)

func ToChatFromCreateRequest(chat *desc.CreateRequest) *model.Chat {
	return &model.Chat{
		UserNames: chat.Usernames,
	}
}

func ToMessageFromSendMessageRequest(message *desc.SendMessageRequest) *model.Message {
	return &model.Message{
		ChatId:   message.ChatId,
		UserFrom: message.From,
		Text:     message.Text,
	}
}
