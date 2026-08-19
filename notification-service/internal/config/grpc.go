package config

import (
	authproto "notification-service/auth-service/proto"
	"log"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var AuthGRPCClient authproto.AuthServiceClient

var authConn *grpc.ClientConn

func InitAuthGRPCClient() {
	addr := os.Getenv("GRPC_AUTH")
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Gagal konek ke auth gRPC: %v", err)
	}
	authConn = conn
	AuthGRPCClient = authproto.NewAuthServiceClient(conn)
	log.Println("Auth gRPC client connected:", addr)
}

func CloseAuthGRPCClient() {
	if authConn != nil {
		authConn.Close()
	}
}
