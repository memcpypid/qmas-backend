package grpcclient

import (
	"context"
	"fmt"
	"gudang-service/auth-service/proto"
	"log"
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
