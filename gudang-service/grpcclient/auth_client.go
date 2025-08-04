package grpcclient

import (
	"context"
	"gudang-service/auth-service/proto"
	"gudang-service/config"

	"time"
)

func ValidateAccessToken(token string) (*proto.ValidateResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return config.AuthGRPCClient.ValidateAccessToken(ctx, &proto.ValidateRequest{
		Token: token,
	})
}
func UserData(UserID string) (*proto.UserDataResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return config.AuthGRPCClient.UserData(ctx, &proto.UserDataRequest{
		UserID: UserID,
	})
}
func UserDataList(UserID []string) (*proto.UserDataResponseList, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return config.AuthGRPCClient.UserDataList(ctx, &proto.UserDataRequestList{UserID: UserID})
}
