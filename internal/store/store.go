package store

import (
	"context"
	"github.com/jackc/pgx/v4/pgxpool"
	"time"
)

type Store struct {
	db *pgxpool.Pool
}

type Message struct {
	ID     int64
	ChatId int64
	From   string
	Text   string
	SentAt time.Time
}

func New(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

func (s *Store) CreateChat(ctx context.Context, users []string) (int64, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var chatID int64
	err = tx.QueryRow(ctx,
		`INSERT INTO chats DEFAULT VALUES RETURNING id`).Scan(&chatID)
	if err != nil {
		return 0, err
	}
	for _, u := range users {
		_, err = tx.Exec(ctx,
			`INSERT INTO chats_users(chat_id, user_name) VALUES($1,$2)`,
			chatID, u)
		if err != nil {
			return 0, err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return 0, err
	}
	return chatID, nil
}

func (s *Store) DeleteChat(ctx context.Context, chatID int64) error {
	_, err := s.db.Exec(ctx, `DELETE FROM chats WHERE id=$1`, chatID)
	return err
}

func (s *Store) SendMessage(ctx context.Context, chatID int64, from, text string) error {
	_, err := s.db.Exec(ctx,
		`INSERT INTO messages(chat_id, from_user, text) VALUES($1,$2,$3)`,
		chatID, from, text)
	return err
}
func (s *Store) GetChat(ctx context.Context, chatID int64) ([]string, error) {
	rows, err := s.db.Query(ctx,
		`SELECT user_name FROM chats_users WHERE chat_id=$1`, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []string
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (s *Store) GetMessages(ctx context.Context, chatID int64) ([]Message, error) {
	rows, err := s.db.Query(ctx,
		`SELECT id, from_user, text, sent_at FROM messages WHERE chat_id=$1 ORDER BY sent_at`,
		chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.From, &m.Text, &m.SentAt); err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	return messages, nil
}
