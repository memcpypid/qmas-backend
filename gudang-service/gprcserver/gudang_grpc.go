package gprcserver

import (
	"context"
	"fmt"
	"net"

	"gudang-service/gudang-service/proto"

	"google.golang.org/grpc"
)

type GudangServer struct {
	proto.UnimplementedGudangServiceServer
}
func (s *GudangServer) GetGudangByID(ctx context.Context, req *proto.GudangRequestByID) (*proto.GudangResponse, error) {
	return &proto.GudangResponse{
		Id:        req.GudangId,
		Nama:      "Gudang Pusat",
		Alamat:    "Jl. Raya",
		DaerahId:  "123",
		WilayahId: "456",
		Aktif:     true,
	}, nil
}

func (s *GudangServer) GetGudangByUserID(ctx context.Context, req *proto.GudangRequestByUserID) (*proto.GudangListResponse, error) {
	return &proto.GudangListResponse{
		Gudangs: []*proto.GudangResponse{
			{Id: "1", Nama: "Gudang A", Alamat: "Jalan A"},
			{Id: "2", Nama: "Gudang B", Alamat: "Jalan B"},
		},
	}, nil
}
func StartGRPCServer() {
	lis, err := net.Listen("tcp", ":50052")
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
