package chat

import (
	"context"
	"github.com/Lina3386/chat-server/internal/converter"
	desc "github.com/Lina3386/chat-server/pkg/note"
)

func (i *Implementation) Create(ctx context.Context, req *desc.CreateRequest) (*desc.CreateResponse, error) {
	id, err := i.chatService.CreateChat(ctx, converter.ToChatFromCreateRequest(req))
	if err != nil {
		return nil, err
	}
	return &desc.CreateResponse{Id: id}, nil
}
