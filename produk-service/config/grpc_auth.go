package config

import (
	"log"
	"os"
	"produk-service/auth-service/proto"

	"sync"

	"google.golang.org/grpc"
)

var (
	AuthGRPCClient proto.AuthServiceClient
	authConn       *grpc.ClientConn
	authOnce       sync.Once
)

func InitAuthGRPCClient() {
	authOnce.Do(func() {
		var err error
		authConn, err = grpc.Dial(os.Getenv("GRPC_AUTH"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf(" Gagal konek ke AuthService: %v", err)
		}
		log.Println("Berhasil konek ke AuthService gRPC")
		AuthGRPCClient = proto.NewAuthServiceClient(authConn)
	})

}

// Tutup koneksi gRPC
func CloseAuthGRPCClient() {
	if authConn != nil {
		err := authConn.Close()
		if err != nil {
			log.Println("Gagal menutup koneksi ProdukService gRPC:", err)
		} else {
			log.Println("Koneksi ProdukService gRPC berhasil ditutup.")
		}
	}
}
