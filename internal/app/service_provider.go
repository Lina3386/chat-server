package app

import (
	"context"
	"github.com/Lina3386/chat-server/internal/api/chat"
	"github.com/Lina3386/chat-server/internal/client/db"
	"github.com/Lina3386/chat-server/internal/client/db/pg"
	"github.com/Lina3386/chat-server/internal/closer"
	"github.com/Lina3386/chat-server/internal/config"
	"github.com/Lina3386/chat-server/internal/config/env"
	"github.com/Lina3386/chat-server/internal/repository"
	chatRepo "github.com/Lina3386/chat-server/internal/repository/chat"
	"github.com/Lina3386/chat-server/internal/service"
	chatService "github.com/Lina3386/chat-server/internal/service/chat"
	"log"
)

type ServiceProvider struct {
	pgCongfig  config.PGConfig
	grpcConfig config.GRPCConfig

	dbclient       db.Client
	chatRepository repository.ChatRepository

	chatService service.ChatService

	chatImpl *chat.Implementation
}

func NewServiceProvider() *ServiceProvider {
	return &ServiceProvider{}
}

func (s *ServiceProvider) PGConfig() config.PGConfig {
	if s.pgCongfig == nil {
		pgConfig, err := env.NewPGConfig()
		if err != nil {
			log.Fatalf("failed to get pg config: #{err.Error()} ")
		}

		s.pgCongfig = pgConfig
	}

	return s.pgCongfig
}

func (s *ServiceProvider) GRPCConfig() config.GRPCConfig {
	if s.grpcConfig == nil {
		grpcConfig, err := env.NewGRPCConfig()
		if err != nil {
			log.Fatalf("failed to get grpc config: #{err.Error()} ")
		}
		s.grpcConfig = grpcConfig
	}
	return s.grpcConfig
}

func (s *ServiceProvider) DBClient(ctx context.Context) db.Client {
	if s.dbclient == nil {
		cl, err := pg.New(ctx, s.PGConfig().DSN())
		if err != nil {
			log.Fatalf("failed to get db client: #{err.Error()} ")
		}
		err = cl.DB().Ping(ctx)
		if err != nil {
			log.Fatalf("oing error: %s", err.Error())
		}

		closer.Add(cl.Close)
		s.dbclient = cl
	}
	return s.dbclient
}

func (s *ServiceProvider) UserRepository(ctx context.Context) repository.ChatRepository {
	if s.chatRepository == nil {
		s.chatRepository = chatRepo.NewRepository(s.DBClient(ctx))
	}
	return s.chatRepository
}

func (s *ServiceProvider) UserService(ctx context.Context) service.ChatService {
	if s.chatService == nil {
		s.chatService = chatService.NewServ(s.UserRepository(ctx))
	}
	return s.chatService
}

func (s *ServiceProvider) UserImplementation(ctx context.Context) *chat.Implementation {
	if s.chatImpl == nil {
		s.chatImpl = chat.NewImplementation(s.UserService(ctx))
	}
	return s.chatImpl
}
