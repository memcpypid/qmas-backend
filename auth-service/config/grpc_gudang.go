package config

import (
	"auth-service/gudang-service/proto"
	"log"
	"os"

	"sync"

	"google.golang.org/grpc"
)

var (
	GudangGRPCClient proto.GudangServiceClient
	gudangConn       *grpc.ClientConn
	onceGudang       sync.Once
)

// Inisialisasi client ProdukService hanya sekali
func InitGudangGRPCClient() {
	onceGudang.Do(func() {
		var err error
		gudangConn, err = grpc.Dial(os.Getenv("GRPC_GUDANG"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek ke ProdukService: %v", err)
		}
		log.Println("Berhasil konek ke ProdukService gRPC")
		GudangGRPCClient = proto.NewGudangServiceClient(gudangConn)
	})
}

// Tutup koneksi gRPC
func CloseGudangGRPCClient() {
	if gudangConn != nil {
		err := gudangConn.Close()
		if err != nil {
			log.Println("Gagal menutup koneksi ProdukService gRPC:", err)
		} else {
			log.Println("Koneksi ProdukService gRPC berhasil ditutup.")
		}
	}
}
