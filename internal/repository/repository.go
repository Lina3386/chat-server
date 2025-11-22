package repository

import (
	"context"

	"github.com/Lina3386/chat-server/internal/model"
)

type ChatRepository interface {
	CreateChat(ctx context.Context, req *model.Chat) (int64, error)
	AddUser(ctx context.Context, userNames []string, chatID int64) error
	DeleteChat(ctx context.Context, id int64) error
	SendMessage(ctx context.Context, message *model.Message) error
}
