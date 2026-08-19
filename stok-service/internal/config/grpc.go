package config

import (
	"log"
	"os"
	"sync"

	authproto "stok-service/auth-service/proto"
	gudangproto "stok-service/gudang-service/proto"
	produkproto "stok-service/produk-service/proto"

	"google.golang.org/grpc"
)

var (
	AuthGRPCClient  authproto.AuthServiceClient
	authConn        *grpc.ClientConn
	authOnce        sync.Once

	ProdukGRPCClient produkproto.ProdukServiceClient
	produkConn       *grpc.ClientConn
	produkOnce       sync.Once

	GudangGRPCClient gudangproto.GudangServiceClient
	gudangConn       *grpc.ClientConn
	gudangOnce       sync.Once
)

func InitAuthGRPCClient() {
	authOnce.Do(func() {
		var err error
		authConn, err = grpc.Dial(os.Getenv("GRPC_AUTH"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek ke AuthService: %v", err)
		}
		log.Println("Berhasil konek ke AuthService gRPC")
		AuthGRPCClient = authproto.NewAuthServiceClient(authConn)
	})
}

func CloseAuthGRPCClient() {
	if authConn != nil {
		if err := authConn.Close(); err != nil {
			log.Println("Gagal menutup koneksi AuthService gRPC:", err)
		}
	}
}

func InitProdukGRPCClient() {
	produkOnce.Do(func() {
		var err error
		produkConn, err = grpc.Dial(os.Getenv("GRPC_PRODUK"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek ke ProdukService: %v", err)
		}
		log.Printf("Berhasil konek ke ProdukService gRPC: %s", os.Getenv("GRPC_PRODUK"))
		ProdukGRPCClient = produkproto.NewProdukServiceClient(produkConn)
	})
}

func CloseProdukGRPCClient() {
	if produkConn != nil {
		if err := produkConn.Close(); err != nil {
			log.Println("Gagal menutup koneksi ProdukService gRPC:", err)
		}
	}
}

func InitGudangGRPCClient() {
	gudangOnce.Do(func() {
		var err error
		gudangConn, err = grpc.Dial(os.Getenv("GRPC_GUDANG"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek ke GudangService: %v", err)
		}
		log.Printf("Berhasil konek ke GudangService gRPC: %s", os.Getenv("GRPC_GUDANG"))
		GudangGRPCClient = gudangproto.NewGudangServiceClient(gudangConn)
	})
}

func CloseGudangGRPCClient() {
	if gudangConn != nil {
		if err := gudangConn.Close(); err != nil {
			log.Println("Gagal menutup koneksi GudangService gRPC:", err)
		}
	}
}
