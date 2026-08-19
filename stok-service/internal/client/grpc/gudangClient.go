package grpcclient

import (
	"context"
	"time"

	gudangproto "stok-service/gudang-service/proto"
	"stok-service/internal/dto"
	"stok-service/internal/service"
)

type gudangGRPCClient struct {
	client gudangproto.GudangServiceClient
}

func NewGudangGRPCClient(client gudangproto.GudangServiceClient) service.GudangClient {
	return &gudangGRPCClient{client: client}
}

func (c *gudangGRPCClient) GetGudangByID(id string) (*dto.GudangInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	resp, err := c.client.GetGudangByID(ctx, &gudangproto.GudangRequestByID{GudangId: id})
	if err != nil {
		return nil, err
	}
	return &dto.GudangInfo{
		ID:        resp.Id,
		Nama:      resp.Nama,
		Alamat:    resp.Alamat,
		DaerahID:  resp.DaerahId,
		WilayahID: resp.WilayahId,
		Aktif:     resp.Aktif,
	}, nil
}

func (c *gudangGRPCClient) GetGudangByUserID(userID string) (*dto.GudangInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	resp, err := c.client.GetGudangByUserID(ctx, &gudangproto.GudangRequestByUserID{UserId: userID})
	if err != nil {
		return nil, err
	}
	return &dto.GudangInfo{
		ID:        resp.Id,
		Nama:      resp.Nama,
		Alamat:    resp.Alamat,
		DaerahID:  resp.DaerahId,
		WilayahID: resp.WilayahId,
		Aktif:     resp.Aktif,
	}, nil
}
