package config

import (
	authproto "berita-service/auth-service/proto"
	"log"
	"os"
	"sync"

	"google.golang.org/grpc"
)

var (
	AuthGRPCClient authproto.AuthServiceClient
	CommProtocol   string
	HTTPAuthURL    string

	authConn *grpc.ClientConn
	authOnce sync.Once
)

func InitAuthGRPCClient() {
	authOnce.Do(func() {
		var err error
		authConn, err = grpc.Dial(os.Getenv("GRPC_AUTH"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek AuthService gRPC: %v", err)
		}
		AuthGRPCClient = authproto.NewAuthServiceClient(authConn)
		log.Println("Berhasil konek ke AuthService gRPC")
	})
}

func CloseAuthGRPCClient() {
	if authConn != nil {
		if err := authConn.Close(); err != nil {
			log.Println("Gagal menutup koneksi AuthService gRPC:", err)
		}
	}
}
