package main

import (
	"context"
	"log"
	"net"

	pb "github.com/limeyez/go-chat-service/sso/internal/api"
	"github.com/limeyez/go-chat-service/sso/internal/auth"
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
	return &pb.RegisterResponse{
		Sub: int32(userId),
	}, nil
}

// Login - aвторизация по почте и паролю
func (*ssoServiceServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {

	data, err := service.Login(req.Eml, req.Psd, req.DId)
	if err != nil {
		return nil, err
	}

	return &pb.LoginResponse{ATkn: data.AccessToken, RTkn: data.Refreshtoken, DSec: data.DeviceSecret}, nil
}

// AuthAccess - аутентификация по access токену
func (*ssoServiceServer) Auth(ctx context.Context, req *pb.AuthRequest) (*pb.AuthResponse, error) {

	userId, err := service.Auth(auth.AccessToken{TokenStr: req.ATkn})
	if err != nil {
		return nil, err
	}

	return &pb.AuthResponse{UId: userId}, nil
}

// AuthRefresh - аутентификация по refresh токену
func (*ssoServiceServer) Refresh(ctx context.Context, req *pb.RotateRefreshRequest) (*pb.RotateRefreshResponse, error) {
	data, err := service.RotateRefreshToken(req.Proof, req.DId, auth.RefreshToken{TokenStr: req.RTkn})
	if err != nil {
		return nil, err
	}

	return &pb.RotateRefreshResponse{
		ATkn: data.ATkn,
		RTkn: data.RTkn,
		DSec: data.DSec,
	}, nil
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
