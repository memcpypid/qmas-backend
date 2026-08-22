package config

import (
	produkproto "cart-service/produk-service/proto"
	"log"
	"os"
	"sync"

	"google.golang.org/grpc"
)

var (
	ProdukGRPCClient produkproto.ProdukServiceClient

	produkConn *grpc.ClientConn
	produkOnce sync.Once
)

func InitProdukGRPCClient() {
	produkOnce.Do(func() {
		var err error
		produkConn, err = grpc.Dial(os.Getenv("GRPC_PRODUK"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek ProdukService gRPC: %v", err)
		}
		ProdukGRPCClient = produkproto.NewProdukServiceClient(produkConn)
		log.Println("Connected to ProdukService gRPC")
	})
}

func CloseProdukGRPCClient() {
	if produkConn != nil {
		produkConn.Close()
	}
}
