package chat

import (
	"github.com/Lina3386/chat-server/internal/service"
	desc "github.com/Lina3386/chat-server/pkg/note"
)

type Implementation struct {
	desc.UnimplementedChatApiServer
	chatService service.ChatService
}

func NewImplementation(chatService service.ChatService) *Implementation {
	return &Implementation{chatService: chatService}
}
