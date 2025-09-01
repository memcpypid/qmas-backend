package gprcserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"

	"gudang-service/config"
	"gudang-service/gudang-service/proto"
	"gudang-service/model"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type GudangServer struct {
	proto.UnimplementedGudangServiceServer
}

func (s *GudangServer) GetGudangByID(ctx context.Context, req *proto.GudangRequestByID) (*proto.GudangResponse, error) {

	var gudangs model.Gudang
	gudangID := req.GetGudangId()

	err := config.DB.
		Model(&model.Gudang{}).
		Where("id = ?", gudangID).
		Preload("UserIDs").
		First(&gudangs).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Errorf(codes.NotFound, "Gudang tidak ditemukan untuk user ID %s", gudangID)
	}
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Gagal mengambil data gudang: %v", err)
	}

	return &proto.GudangResponse{
		Id:        gudangs.ID.String(),
		Nama:      gudangs.Nama,
		Alamat:    gudangs.Alamat,
		DaerahId:  gudangs.DaerahID.String(),
		WilayahId: gudangs.WilayahID.String(),
		Aktif:     gudangs.Aktif,
	}, nil
}

func (s *GudangServer) GetGudangByUserID(ctx context.Context, req *proto.GudangRequestByUserID) (*proto.GudangResponse, error) {
	var gudangs model.Gudang
	userID := req.GetUserId()

	err := config.DB.
		Model(&model.Gudang{}).
		Joins("JOIN gudang_users ON gudangs.id = gudang_users.gudang_id").
		Where("gudang_users.user_id = ?", userID).
		Preload("UserIDs").
		First(&gudangs).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Errorf(codes.NotFound, "Gudang tidak ditemukan untuk user ID %s", userID)
	}
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Gagal mengambil data gudang: %v", err)
	}

	return &proto.GudangResponse{
		Id:        gudangs.ID.String(),
		Nama:      gudangs.Nama,
		Alamat:    gudangs.Alamat,
		DaerahId:  gudangs.DaerahID.String(),
		WilayahId: gudangs.WilayahID.String(),
		Aktif:     gudangs.Aktif,
	}, nil
}
func (s *GudangServer) GetAllGudang(ctx context.Context, req *proto.Empty) (*proto.GudangListResponse, error) {
	var gudangs []model.Gudang

	err := config.DB.Find(&gudangs).Error
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Gagal mengambil semua data gudang: %v", err)
	}

	// mapping ke response proto
	var gudangResponses []*proto.GudangResponse
	for _, g := range gudangs {
		gudangResponses = append(gudangResponses, &proto.GudangResponse{
			Id:        g.ID.String(),
			Nama:      g.Nama,
			Alamat:    g.Alamat,
			DaerahId:  g.DaerahID.String(),
			WilayahId: g.WilayahID.String(),
			Aktif:     g.Aktif,
		})
	}

	return &proto.GudangListResponse{
		Gudangs: gudangResponses,
	}, nil
}

func StartGRPCServer() {
	lis, err := net.Listen("tcp", os.Getenv("GRPC_GUDANG"))
	if err != nil {
		panic(fmt.Sprintf("gagal listen: %v", err))
	}
	grpcServer := grpc.NewServer()
	proto.RegisterGudangServiceServer(grpcServer, &GudangServer{})
	fmt.Println("gRPC Gudang Service running on port 50052")
	if err := grpcServer.Serve(lis); err != nil {
		panic(fmt.Sprintf("gagal serve: %v", err))
	}
}
