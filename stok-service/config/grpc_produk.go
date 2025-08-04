package config

import (
	"log"
	"os"
	"stok-service/produk-service/proto"
	"sync"

	"google.golang.org/grpc"
)

var (
	ProdukGRPCClient proto.ProdukServiceClient
	produkConn       *grpc.ClientConn
	onceProduk       sync.Once
)

// Inisialisasi client ProdukService hanya sekali
func InitProdukGRPCClient() {
	onceProduk.Do(func() {
		var err error
		produkConn, err = grpc.Dial(os.Getenv("GRPC_PRODUK"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek ke ProdukService: %v", err)
		}
		log.Printf("Berhasil konek ke ProdukService gRPC :%s", os.Getenv("GRPC_PRODUK"))
		ProdukGRPCClient = proto.NewProdukServiceClient(produkConn)
	})
}

// Tutup koneksi gRPC
func CloseProdukGRPCClient() {
	if produkConn != nil {
		err := produkConn.Close()
		if err != nil {
			log.Println("Gagal menutup koneksi ProdukService gRPC:", err)
		} else {
			log.Println("Koneksi ProdukService gRPC berhasil ditutup.")
		}
	}
}
