package config

import (
	authproto "produk-service/auth-service/proto"
	gudangproto "produk-service/gudang-service/proto"
	stokproto "produk-service/stok-service/proto"
	"log"
	"os"
	"sync"

	"google.golang.org/grpc"
)

var (
	AuthGRPCClient   authproto.AuthServiceClient
	GudangGRPCClient gudangproto.GudangServiceClient
	StokGRPCClient   stokproto.StokServiceClient
	CommProtocol     string
	HTTPGudangURL    string
	HTTPStokURL      string

	authConn   *grpc.ClientConn
	gudangConn *grpc.ClientConn
	stokConn   *grpc.ClientConn
	authOnce   sync.Once
	gudangOnce sync.Once
	stokOnce   sync.Once
)

func InitAuthGRPCClient() {
	authOnce.Do(func() {
		var err error
		authConn, err = grpc.Dial(os.Getenv("GRPC_AUTH"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek ke AuthService: %v", err)
		}
		AuthGRPCClient = authproto.NewAuthServiceClient(authConn)
	})
}

func CloseAuthGRPCClient() {
	if authConn != nil {
		authConn.Close()
	}
}

func InitGudangGRPCClient() {
	gudangOnce.Do(func() {
		var err error
		gudangConn, err = grpc.Dial(os.Getenv("GRPC_GUDANG"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek ke GudangService: %v", err)
		}
		GudangGRPCClient = gudangproto.NewGudangServiceClient(gudangConn)
	})
}

func CloseGudangGRPCClient() {
	if gudangConn != nil {
		gudangConn.Close()
	}
}

func InitStokGRPCClient() {
	stokOnce.Do(func() {
		var err error
		stokConn, err = grpc.Dial(os.Getenv("GRPC_STOK"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek ke StokService: %v", err)
		}
		StokGRPCClient = stokproto.NewStokServiceClient(stokConn)
	})
}

func CloseStokGRPCClient() {
	if stokConn != nil {
		stokConn.Close()
	}
}
