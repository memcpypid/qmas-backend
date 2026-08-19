package grpcclient

import (
	"context"
	"time"

	authproto "stok-service/auth-service/proto"
	"stok-service/internal/dto"
	"stok-service/internal/service"
)

type authGRPCClient struct {
	client authproto.AuthServiceClient
}

func NewAuthGRPCClient(client authproto.AuthServiceClient) service.AuthClient {
	return &authGRPCClient{client: client}
}

func (c *authGRPCClient) ValidateToken(token string) (*dto.AuthInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	resp, err := c.client.ValidateAccessToken(ctx, &authproto.ValidateRequest{Token: token})
	if err != nil {
		return nil, err
	}
	return &dto.AuthInfo{
		UserID: resp.UserId,
		Role:   resp.Role,
	}, nil
}
