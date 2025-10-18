package main

import (
	"context"
	"github.com/Lina3386/chat-server/pkg/note"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	address     = "localhost:50051"
	dialTimeout = time.Second * 5
	rpcTimeout  = time.Second * 5
)

func main() {
	// Устанавливаем соединение с gRPC-сервером
	ctx, cancel := context.WithTimeout(context.Background(), dialTimeout)
	defer cancel()

	conn, err := grpc.DialContext(ctx, address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to dial %s: %v", address, err)
	}
	defer conn.Close()

	client := note.NewChatApiClient(conn)

	// 1. Создаём новый чат
	ctx, cancel = context.WithTimeout(context.Background(), rpcTimeout)
	defer cancel()

	createResp, err := client.Create(ctx, &note.CreateRequest{
		Usernames: []string{"alice", "bob"},
	})
	if err != nil {
		log.Fatalf("Create RPC failed: %v", err)
	}
	chatID := createResp.GetId()
	log.Printf("CreateResponse: chat ID = %d", chatID)

	// 2. Получаем информацию о чате
	ctx, cancel = context.WithTimeout(context.Background(), rpcTimeout)
	defer cancel()

	getChatResp, err := client.GetChat(ctx, &note.GetChatRequest{
		Id: chatID,
	})
	if err != nil {
		log.Fatalf("GetChat RPC failed: %v", err)
	}
	log.Printf("GetChatResponse: chat ID = %d, users = %v", getChatResp.GetId(), getChatResp.GetUsernames())

	// 3. Отправляем сообщение в чат
	ctx, cancel = context.WithTimeout(context.Background(), rpcTimeout)
	defer cancel()

	sendResp, err := client.SendMessage(ctx, &note.SendMessageRequest{
		ChatId:    chatID,
		From:      "alice",
		Text:      "Hello, Bob!",
		Timestamp: timestamppb.Now(),
	})
	if err != nil {
		log.Fatalf("SendMessage RPC failed: %v", err)
	}
	var e *emptypb.Empty = sendResp.GetEmpty()
	log.Printf("SendMessageResponse: %v", e)

	// 4. Получаем все сообщения из чата
	ctx, cancel = context.WithTimeout(context.Background(), rpcTimeout)
	defer cancel()

	getMsgsResp, err := client.GetMessages(ctx, &note.GetMessagesRequest{
		ChatId: chatID,
	})
	if err != nil {
		log.Fatalf("GetMessages RPC failed: %v", err)
	}
	log.Printf("GetMessagesResponse: %d messages", len(getMsgsResp.GetMessages()))
	for _, msg := range getMsgsResp.GetMessages() {
		log.Printf("  [%d] %s -> %s at %v",
			msg.GetId(), msg.GetFrom(), msg.GetText(), msg.GetSentAt().AsTime(),
		)
	}

	// 5. Удаляем чат
	ctx, cancel = context.WithTimeout(context.Background(), rpcTimeout)
	defer cancel()

	delResp, err := client.Delete(ctx, &note.DeleteRequest{
		Id: chatID,
	})
	if err != nil {
		log.Fatalf("Delete RPC failed: %v", err)
	}
	log.Printf("DeleteResponse: %v", delResp.GetEmpty())
}
