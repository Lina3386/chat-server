package chat

import (
	"context"
	desc "github.com/Lina3386/chat-server/pkg/note"
	"google.golang.org/protobuf/types/known/emptypb"
)

func (i *Implementation) Delete(ctx context.Context, req *desc.DeleteRequest) (*desc.DeleteResponse, error) {
	if err := i.chatService.DeleteChat(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &desc.DeleteResponse{Empty: &emptypb.Empty{}}, nil
}
