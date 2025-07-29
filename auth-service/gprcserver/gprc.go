package gprcserver

import (
	"context"
	"fmt"
	"log"
	"net"

	"auth-service/auth-service/proto"
	"auth-service/utils"

	"google.golang.org/grpc"
)

type AuthServer struct {
	proto.UnimplementedAuthServiceServer
}

func (s *AuthServer) ValidateAccessToken(ctx context.Context, req *proto.ValidateRequest) (*proto.ValidateResponse, error) {
	tokenStr := req.GetToken()

	claims, err := utils.ParseToken(tokenStr)
	if err != nil {
		return &proto.ValidateResponse{
			Valid:   false,
			Message: "Token tidak valid",
		}, nil
	}

	return &proto.ValidateResponse{
		UserId:  claims.UserID,
		Role:    claims.Role,
		Valid:   true,
		Message: "Token valid",
	}, nil
}

func StartGRPCServer() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		panic(fmt.Sprintf("gagal listen: %v", err))
	}

	grpcServer := grpc.NewServer()
	proto.RegisterAuthServiceServer(grpcServer, &AuthServer{})

	log.Println("gRPC Auth Service running on port 50051")
	if err := grpcServer.Serve(lis); err != nil {
		panic(fmt.Sprintf("gagal serve: %v", err))
	}
}
