package main

import (
	"context"
	"log"
	"net"

	pb "github.com/limeyez/go-chat-service/sso/internal/api"
	sso "github.com/limeyez/go-chat-service/sso/internal/api"
	"github.com/limeyez/go-chat-service/sso/internal/service"
	"google.golang.org/grpc"
)

type ssoServiceServer struct {
	pb.UnimplementedSsoServer
}

func (*ssoServiceServer) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	log.Printf("Регистрация пользователя с email: %v", req.Eml)

	userId, err := service.Register(req.Eml, req.Psd)

	if err != nil {
		return nil, err
	}
	return &sso.RegisterResponse{
		Sub: int32(userId),
	}, nil
}

func (*ssoServiceServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {

	data, err := service.Login(req.Eml, req.Psd)
	if err != nil {
		return nil, err
	}

	return &pb.LoginResponse{
		AuthData: &pb.TokenAndUserID{
			Sub: int32(data.UserId),
			Tkn: data.Token,
		},
	}, nil
}

func (*ssoServiceServer) Auth(ctx context.Context, req *pb.AuthRequest) (*pb.AuthResponse, error) {
	log.Printf("Аутентификация пользователя с данными: %v", req)

	//Код аутентификации

	return &pb.AuthResponse{}, nil
}

func main() {
	const PORT = ":50051"
	listener, err := net.Listen("tcp", PORT)
	if err != nil {
		log.Fatalf("ошибка запуска сервера: %v", err)
	}
	grpcServer := grpc.NewServer()
	pb.RegisterSsoServer(grpcServer, &ssoServiceServer{})
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("ошибка запуска сервера: %v", err)
	}
}
