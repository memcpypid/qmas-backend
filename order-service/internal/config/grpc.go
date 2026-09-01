package config

import (
	"log"
	authproto "order-service/auth-service/proto"
	gudangproto "order-service/gudang-service/proto"
	httpclient "order-service/internal/client/http"
	notifproto "order-service/notification-service/proto"
	produkproto "order-service/produk-service/proto"
	stokproto "order-service/stok-service/proto"
	"os"
	"sync"

	"google.golang.org/grpc"
)

var (
	AuthGRPCClient    authproto.AuthServiceClient
	GudangGRPCClient  gudangproto.GudangServiceClient
	ProdukGRPCClient  produkproto.ProdukServiceClient
	StokGRPCClient    stokproto.StokServiceClient
	NotifGRPCClient   notifproto.NotificationServiceClient
	AuthEcommerceHTTP *httpclient.AuthEcommerceClient
	ProdukHTTP        *httpclient.ProdukHTTPClient
	GudangHTTP        *httpclient.GudangHTTPClient
	StokHTTP          *httpclient.StokHTTPClient
	NotifHTTPURL      string
	CommProtocol      string

	authConn   *grpc.ClientConn
	gudangConn *grpc.ClientConn
	produkConn *grpc.ClientConn
	stokConn   *grpc.ClientConn
	notifConn  *grpc.ClientConn

	authOnce   sync.Once
	gudangOnce sync.Once
	produkOnce sync.Once
	stokOnce   sync.Once
	notifOnce  sync.Once
)

func InitAuthGRPCClient() {
	authOnce.Do(func() {
		var err error
		authConn, err = grpc.Dial(os.Getenv("GRPC_AUTH"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek AuthService gRPC: %v", err)
		}
		AuthGRPCClient = authproto.NewAuthServiceClient(authConn)
		log.Println("Connected to AuthService gRPC")
	})
}

func InitGudangGRPCClient() {
	gudangOnce.Do(func() {
		var err error
		gudangConn, err = grpc.Dial(os.Getenv("GRPC_GUDANG"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek GudangService gRPC: %v", err)
		}
		GudangGRPCClient = gudangproto.NewGudangServiceClient(gudangConn)
		log.Println("Connected to GudangService gRPC")
	})
}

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

func InitStokGRPCClient() {
	stokOnce.Do(func() {
		var err error
		stokConn, err = grpc.Dial(os.Getenv("GRPC_STOK"), grpc.WithInsecure())
		if err != nil {
			log.Fatalf("Gagal konek StokService gRPC: %v", err)
		}
		StokGRPCClient = stokproto.NewStokServiceClient(stokConn)
		log.Println("Connected to StokService gRPC")
	})
}

func InitAuthEcommerceHTTPClient(baseURL string) {
	AuthEcommerceHTTP = httpclient.NewAuthEcommerceClient(baseURL)
}

func InitNotifGRPCClient() {
	notifOnce.Do(func() {
		var err error
		notifConn, err = grpc.Dial(os.Getenv("GRPC_NOTIFICATION"), grpc.WithInsecure())
		if err != nil {
			log.Printf("Gagal konek NotificationService gRPC: %v (notifikasi via HTTP akan digunakan)", err)
			return
		}
		NotifGRPCClient = notifproto.NewNotificationServiceClient(notifConn)
		log.Println("Connected to NotificationService gRPC")
	})
}

func InitHTTPClients(produkURL, gudangURL, stokURL string) {
	ProdukHTTP = httpclient.NewProdukHTTPClient(produkURL)
	GudangHTTP = httpclient.NewGudangHTTPClient(gudangURL)
	StokHTTP = httpclient.NewStokHTTPClient(stokURL)
}

func CloseAllGRPCClients() {
	for _, conn := range []*grpc.ClientConn{authConn, gudangConn, produkConn, stokConn, notifConn} {
		if conn != nil {
			conn.Close()
		}
	}
}
