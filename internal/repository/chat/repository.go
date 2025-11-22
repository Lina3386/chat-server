package chat

import (
	"context"

	"github.com/Lina3386/chat-server/internal/client/db"
	"github.com/Lina3386/chat-server/internal/model"
	"github.com/Lina3386/chat-server/internal/repository"
	sq "github.com/Masterminds/squirrel"
)

const (
	chatsTable     = "chats"
	chatUsersTable = "chat_users"
	messagesTable  = "messages"
	idColumn       = "id"
	chatIdColumn   = "chat_id"
	userNameColumn = "user_name"
	fromUserColumn = "from_user"
	textColumn     = "text"

	defaultText     = "DEFAULT"
	returningIdText = "RETURNING ID"
)

type repo struct {
	db db.Client
}

func NewRepository(db db.Client) repository.ChatRepository {
	return &repo{db: db}
}

func (r *repo) CreateChat(ctx context.Context, req *model.Chat) (int64, error) {
	buildInsertChat := sq.Insert(chatsTable).
		PlaceholderFormat(sq.Dollar).
		Columns(idColumn).
		Values(sq.Expr(defaultText)).
		Suffix(returningIdText)

	query, args, err := buildInsertChat.ToSql()
	if err != nil {
		return 0, err
	}

	var chatId int64

	q := db.Query{
		Name:     "chat_repository.CreateChat",
		QueryRaw: query,
	}

	err = r.db.DB().QueryRowContext(ctx, q, args...).Scan(&chatId)
	if err != nil {
		return 0, err
	}

	return chatId, nil
}

func (r *repo) AddUser(ctx context.Context, userNames []string, chatId int64) error {
	buildInsertUsers := sq.Insert(chatUsersTable).
		PlaceholderFormat(sq.Dollar).
		Columns(chatIdColumn, userNameColumn, fromUserColumn)
	for _, userName := range userNames {
		buildInsertUsers = buildInsertUsers.Values(chatId, userName)
	}

	query, args, err := buildInsertUsers.ToSql()
	if err != nil {
		return err
	}

	q := db.Query{
		Name:     "chat_repository.AddUsersToNewChat",
		QueryRaw: query,
	}

	_, err = r.db.DB().ExecContext(ctx, q, args...)
	if err != nil {
		return err
	}
	return nil
}

func (r *repo) DeleteChat(ctx context.Context, id int64) error {
	builderDelete := sq.Delete(chatsTable).
		PlaceholderFormat(sq.Dollar).
		Where(sq.Eq{idColumn: id})

	query, args, err := builderDelete.ToSql()
	if err != nil {
		return err
	}

	q := db.Query{
		Name:     "chat_repository.DeleteChat",
		QueryRaw: query,
	}

	_, err = r.db.DB().ExecContext(ctx, q, args...)
	if err != nil {
		return err
	}
	return nil
}

func (r *repo) SendMessage(ctx context.Context, req *model.Message) error {
	builderInsertMessage := sq.Insert(messagesTable).
		PlaceholderFormat(sq.Dollar).
		Columns(chatIdColumn, fromUserColumn, textColumn).
		Values(req.ChatId, req.UserFrom, req.Text)

	query, args, err := builderInsertMessage.ToSql()
	if err != nil {
		return err
	}

	q := db.Query{
		Name:     "chat_repository.SendMessage",
		QueryRaw: query,
	}

	_, err = r.db.DB().ExecContext(ctx, q, args...)
	if err != nil {
		return err
	}
	return nil
}
