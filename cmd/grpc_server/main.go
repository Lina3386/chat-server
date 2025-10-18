package main

import (
	"context"
	"github.com/Lina3386/chat-server/internal/config"
	"github.com/Lina3386/chat-server/pkg/note"
	"github.com/jackc/pgx/v4/pgxpool"
	"google.golang.org/protobuf/types/known/timestamppb"
	"log"
	"net"

	"github.com/Lina3386/chat-server/internal/store"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"google.golang.org/protobuf/types/known/emptypb"
)

type server struct {
	note.UnimplementedChatApiServer
	store *store.Store
}

func (s *server) Create(ctx context.Context, req *note.CreateRequest) (*note.CreateResponse, error) {
	id, err := s.store.CreateChat(ctx, req.GetUsernames())
	if err != nil {
		return nil, err
	}
	return &note.CreateResponse{Id: id}, nil
}

func (s *server) Delete(ctx context.Context, req *note.DeleteRequest) (*note.DeleteResponse, error) {
	if err := s.store.DeleteChat(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &note.DeleteResponse{Empty: &emptypb.Empty{}}, nil
}

func (s *server) SendMessage(ctx context.Context, req *note.SendMessageRequest) (*note.SendMessageResponse, error) {
	chatID := req.GetChatId()
	from := req.GetFrom()
	text := req.GetText()

	if err := s.store.SendMessage(ctx, chatID, from, text); err != nil {
		return nil, err
	}
	return &note.SendMessageResponse{Empty: &emptypb.Empty{}}, nil
}

func (s *server) GetChat(ctx context.Context, req *note.GetChatRequest) (*note.GetChatResponse, error) {
	log.Printf("GetChat ID: %d", req.GetId())

	users, err := s.store.GetChat(ctx, req.GetId())
	if err != nil {
		log.Printf("GetChat error: %v", err)
		return nil, err
	}

	log.Printf("Chat %d has %d users", req.GetId(), len(users))
	return &note.GetChatResponse{
		Id:        req.GetId(),
		Usernames: users,
	}, nil
}

func (s *server) GetMessages(ctx context.Context, req *note.GetMessagesRequest) (*note.GetMessagesResponse, error) {
	log.Printf("GetMessages for chat ID: %d", req.GetChatId())

	messages, err := s.store.GetMessages(ctx, req.GetChatId())
	if err != nil {
		log.Printf("GetMessages error: %v", err)
		return nil, err
	}

	// Конвертируем store.Message в protobuf Message
	pbMessages := make([]*note.Message, 0, len(messages))
	for _, m := range messages {
		pbMessages = append(pbMessages, &note.Message{
			Id:     m.ID,
			ChatId: m.ChatId,
			From:   m.From,
			Text:   m.Text,
			SentAt: timestamppb.New(m.SentAt),
		})
	}

	log.Printf("Retrieved %d messages from chat %d", len(messages), req.GetChatId())
	return &note.GetMessagesResponse{Messages: pbMessages}, nil
}

func main() {
	grpcCfg, pgCfg, err := config.Load(".env")
	if err != nil {
		log.Fatalf("config load: %v", err)
	}

	pool, err := pgxpool.Connect(context.Background(), pgCfg.DSN())
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	st := store.New(pool)

	lis, err := net.Listen("tcp", grpcCfg.Address())
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	reflection.Register(grpcServer)
	note.RegisterChatApiServer(grpcServer, &server{store: st})

	log.Printf("gRPC server listening at %s", grpcCfg.Address())
	log.Fatal(grpcServer.Serve(lis))
}
