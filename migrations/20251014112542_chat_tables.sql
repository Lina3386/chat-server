-- +goose Up
CREATE TABLE chats (
    id SERIAL PRIMARY KEY
);

CREATE TABLE chats_users (
    id SERIAL PRIMARY KEY,
    chat_id INTEGER NOT NULL REFERENCES chats (id) ON DELETE CASCADE,
    user_name TEXT NOT NULL
);

CREATE TABLE messages
(
    id SERIAL PRIMARY KEY,
    chat_id INTEGER NOT NULL REFERENCES chats (id) ON DELETE CASCADE,
    from_user TEXT NOT NULL ,
    text TEXT NOT NULL,
    sent_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_messages_chat_id ON messages(chat_id);

-- +goose Down
DROP TABLE messages;
DROP TABLE chats_users;
DROP TABLE chats;
