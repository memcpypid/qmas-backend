package config

import (
	authproto "gudang-service/auth-service/proto"
	"log"
	"os"
	"sync"

	"google.golang.org/grpc"
)

var (
	AuthGRPCClient authproto.AuthServiceClient
	authConn       *grpc.ClientConn
	authOnce       sync.Once
)

func InitAuthGRPCClient() {
	authOnce.Do(func() {
		var err error
		authConn, err = grpc.Dial(os.Getenv("GRPC_AUTH"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek ke AuthService: %v", err)
		}
		AuthGRPCClient = authproto.NewAuthServiceClient(authConn)
		log.Println("Konek ke AuthService gRPC berhasil")
	})
}

func CloseAuthGRPCClient() {
	if authConn != nil {
		authConn.Close()
	}
}
