package config

import (
	"log"
	"os"
	"produk-service/stok-service/proto"
	"sync"

	"google.golang.org/grpc"
)

var (
	StokGRPCClient proto.StokServiceClient
	stokconn       *grpc.ClientConn
	oncestok       sync.Once
)

func InitStokGRPCClient() {
	oncestok.Do(func() {
		var err error
		stokconn, err = grpc.Dial(os.Getenv("GRPC_STOK"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek ke Stok: %v", err)
		}
		log.Printf("Berhasil konek ke Stok gRPC :%s", os.Getenv("GRPC_STOK"))
		StokGRPCClient = proto.NewStokServiceClient(stokconn)
	})
}

func CloseStokGRPCClient() {
	if stokconn != nil {
		err := stokconn.Close()
		if err != nil {
			log.Println("Gagal menutup koneksi Stok gRPC:", err)
		} else {
			log.Println("Koneksi Stok gRPC berhasil ditutup.")
		}
	}
}
