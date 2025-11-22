package model

type Chat struct {
	UserNames []string
}

type Message struct {
	ChatId   int64
	UserFrom string
	Text     string
}
