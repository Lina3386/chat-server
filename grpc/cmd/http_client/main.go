package main

import (
	"context"
	desc "github.com/Lina3386/chat-server/grpc/pkg/note"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const address = "localhost:50051"

func main() {
	conn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := desc.NewChatApiClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	CrResp, err := client.Create(ctx, &desc.CreateRequest{
		Usernames: make([]string, 0),
	})
	if err != nil {
		log.Fatalf("Create: %v", err)
	}

	log.Printf("CreateResponse: id = %v", CrResp.GetId())

	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	DelResp, err := client.Delete(ctx, &desc.DeleteRequest{
		Id: CrResp.GetId(),
	})
	if err != nil {
		log.Fatalf("Delete: %v", err)
	}

	log.Printf("Send message: %d", DelResp.GetEmpty())

	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	SendMesResp, err := client.SendMessage(ctx, &desc.SendMessageRequest{
		From:      address,
		Text:      "lalalala",
		Timestamp: nil,
	})
	if err != nil {
		log.Fatalf("SendMessage: %v", err)
	}

	log.Printf("SendMessage: %d", SendMesResp.GetEmpty())
}
