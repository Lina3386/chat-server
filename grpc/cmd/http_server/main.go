package main

import (
	"context"
	"fmt"
	"log"
	"net"

	desc "github.com/Lina3386/chat-server/grpc/pkg/note"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"google.golang.org/protobuf/types/known/emptypb"
)

const grpcPort = 50051

type server struct {
	desc.UnimplementedChatApiServer
}

func (s *server) Create(ctx context.Context, req *desc.CreateRequest) (*desc.CreateResponse, error) {
	log.Printf("======= Create User =======")
	log.Printf("Usernames: %v", req.GetUsernames())

	return &desc.CreateResponse{
		Id: 12345,
	}, nil
}

func (s *server) Delete(ctx context.Context, req *desc.DeleteRequest) (*desc.DeleteResponse, error) {
	log.Printf("======= Delete User =======")
	log.Printf("Id: %d", req.GetId())

	return &desc.DeleteResponse{
		Empty: &emptypb.Empty{},
	}, nil
}

func (s *server) SendMessage(ctx context.Context, req *desc.SendMessageRequest) (*desc.SendMessageResponse, error) {
	log.Printf("======= Send Message =======")
	log.Printf("From: %s", req.GetFrom())
	log.Printf("Text: %s", req.GetText())
	log.Printf("Timestamp: %v", req.GetTimestamp().AsTime())

	return &desc.SendMessageResponse{
		Empty: &emptypb.Empty{},
	}, nil
}
func main() {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", grpcPort))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	reflection.Register(s)
	desc.RegisterChatApiServer(s, &server{})

	log.Printf("Server listening at %v", lis.Addr())

	if err := s.Serve(lis); err != nil {
	}

}
