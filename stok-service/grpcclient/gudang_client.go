package grpcclient

import (
	"context"
	"stok-service/config"
	"stok-service/gudang-service/proto"
	"time"
)

func GetGudangByID(id string) (*proto.GudangResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return config.GudangGRPCClient.GetGudangByID(ctx, &proto.GudangRequestByID{
		GudangId: id,
	})
}

func GetGudangByUserID(userId string) (*proto.GudangResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	return config.GudangGRPCClient.GetGudangByUserID(ctx, &proto.GudangRequestByUserID{
		UserId: userId,
	})
}
