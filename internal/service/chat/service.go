package chat

import (
	"github.com/Lina3386/chat-server/internal/repository"
	def "github.com/Lina3386/chat-server/internal/service"
)

var _ def.ChatService = (*serv)(nil)

type serv struct {
	chatRepository repository.ChatRepository
}

func NewServ(chatRepository repository.ChatRepository) *serv {
	return &serv{
		chatRepository,
	}
}
