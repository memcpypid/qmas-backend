package grpcserver

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"

	"gudang-service/internal/config"
	"gudang-service/internal/entity"
	gudangproto "gudang-service/gudang-service/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type GudangServer struct {
	gudangproto.UnimplementedGudangServiceServer
}

func (s *GudangServer) GetGudangByID(ctx context.Context, req *gudangproto.GudangRequestByID) (*gudangproto.GudangResponse, error) {
	var g entity.Gudang
	err := config.DB.Where("id = ?", req.GetGudangId()).Preload("UserIDs").First(&g).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Errorf(codes.NotFound, "Gudang tidak ditemukan")
	}
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Gagal: %v", err)
	}
	return &gudangproto.GudangResponse{
		Id: g.ID.String(), Nama: g.Nama, Alamat: g.Alamat,
		DaerahId: g.DaerahID.String(), WilayahId: g.WilayahID.String(), Aktif: g.Aktif, Tipe: g.Tipe,
	}, nil
}

func (s *GudangServer) GetGudangByUserID(ctx context.Context, req *gudangproto.GudangRequestByUserID) (*gudangproto.GudangResponse, error) {
	var g entity.Gudang
	err := config.DB.
		Joins("JOIN gudang_users ON gudangs.id = gudang_users.gudang_id").
		Where("gudang_users.user_id = ?", req.GetUserId()).
		Preload("UserIDs").First(&g).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Errorf(codes.NotFound, "Gudang tidak ditemukan")
	}
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Gagal: %v", err)
	}
	return &gudangproto.GudangResponse{
		Id: g.ID.String(), Nama: g.Nama, Alamat: g.Alamat,
		DaerahId: g.DaerahID.String(), WilayahId: g.WilayahID.String(), Aktif: g.Aktif, Tipe: g.Tipe,
	}, nil
}

func (s *GudangServer) GetAllGudang(ctx context.Context, req *gudangproto.Empty) (*gudangproto.GudangListResponse, error) {
	var list []entity.Gudang
	if err := config.DB.Find(&list).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "Gagal: %v", err)
	}
	var responses []*gudangproto.GudangResponse
	for _, g := range list {
		responses = append(responses, &gudangproto.GudangResponse{
			Id: g.ID.String(), Nama: g.Nama, Alamat: g.Alamat,
			DaerahId: g.DaerahID.String(), WilayahId: g.WilayahID.String(), Aktif: g.Aktif, Tipe: g.Tipe,
		})
	}
	return &gudangproto.GudangListResponse{Gudangs: responses}, nil
}

func StartGRPCServer() {
	lis, err := net.Listen("tcp", os.Getenv("GRPC_GUDANG"))
	if err != nil {
		panic(fmt.Sprintf("gagal listen: %v", err))
	}
	srv := grpc.NewServer()
	gudangproto.RegisterGudangServiceServer(srv, &GudangServer{})
	reflection.Register(srv)
	log.Println("gRPC Gudang Service running on", os.Getenv("GRPC_GUDANG"))
	if err := srv.Serve(lis); err != nil {
		panic(fmt.Sprintf("gagal serve: %v", err))
	}
}
