package config

import (
	"log"
	"os"
	"produk-service/gudang-service/proto"
	"sync"

	"google.golang.org/grpc"
)

var (
	GudangGRPCClient proto.GudangServiceClient
	gudangConn       *grpc.ClientConn
	onceGudang       sync.Once
)

func InitGudangGRPCClient() {
	onceGudang.Do(func() {
		var err error
		gudangConn, err = grpc.Dial(os.Getenv("GRPC_GUDANG"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek ke GudangService: %v", err)
		}
		log.Printf("Berhasil konek ke GudangService gRPC :%s", os.Getenv("GRPC_GUDANG"))
		GudangGRPCClient = proto.NewGudangServiceClient(gudangConn)
	})
}

func CloseGudangGRPCClient() {
	if gudangConn != nil {
		err := gudangConn.Close()
		if err != nil {
			log.Println("Gagal menutup koneksi GudangService gRPC:", err)
		} else {
			log.Println("Koneksi GudangService gRPC berhasil ditutup.")
		}
	}
}
