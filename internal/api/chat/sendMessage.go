package chat

import (
	"context"
	"github.com/Lina3386/chat-server/internal/converter"
	desc "github.com/Lina3386/chat-server/pkg/note"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (i *Implementation) SendMessage(ctx context.Context, req *desc.SendMessageRequest) (*desc.SendMessageResponse, error) {
	if err := i.chatService.SendMessage(ctx, converter.ToMessageFromSendMessageRequest(req)); err != nil {
		return nil, err
	}
	return &desc.SendMessageResponse{Empty: &emptypb.Empty{}}, nil
}
