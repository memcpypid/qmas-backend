package grpcclient

import (
	"berita-service/auth-service/proto"
	"context"
	"fmt"
	"log"

	"sync"
	"time"

	"google.golang.org/grpc"
)

type AuthClient struct {
	conn   *grpc.ClientConn
	client proto.AuthServiceClient
}

// ValidateAccessToken implements proto.AuthServiceClient.
// func (a *AuthClient) ValidateAccessToken(ctx context.Context, in *proto.ValidateRequest, opts ...grpc.CallOption) (*proto.ValidateResponse, error) {
// 	panic("unimplemented")
// }

func NewAuthClient(address string) (*AuthClient, error) {
	conn, err := grpc.Dial(address, grpc.WithInsecure())
	if err != nil {
		return nil, fmt.Errorf("gagal konek ke AuthService: %w", err)
	}

	client := proto.NewAuthServiceClient(conn)
	log.Println("✅ Berhasil konek ke Auth Service di", address)
	return &AuthClient{conn: conn, client: client}, nil
}

func (a *AuthClient) ValidateAccessToken(token string) (*proto.ValidateResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return a.client.ValidateAccessToken(ctx, &proto.ValidateRequest{
		Token: token,
	})
}

func (a *AuthClient) Close() {
	a.conn.Close()
}

var (
	authClient proto.AuthServiceClient
	authOnce   sync.Once
)

func InitAuthGRPCClient() proto.AuthServiceClient {
	authOnce.Do(func() {
		conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
		if err != nil {
			log.Fatalf("❌ Gagal konek ke AuthService: %v", err)
		}
		log.Println("✅ Berhasil konek ke AuthService gRPC")
		authClient = proto.NewAuthServiceClient(conn)
	})
	return authClient
}
