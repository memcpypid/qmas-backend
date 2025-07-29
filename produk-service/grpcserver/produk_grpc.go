package grpcserver

import (
	"context"
	"fmt"
	"log"
	"net"

	"produk-service/produk-service/proto"

	"google.golang.org/grpc"
)

type ProdukServer struct {
	proto.UnimplementedProdukServiceServer
}

func (s *ProdukServer) GetProdukByID(ctx context.Context, req *proto.ProdukRequestByID) (*proto.ProdukResponse, error) {
	return &proto.ProdukResponse{
		Id:       req.ProdukId,
		Nama:     "Aqua Botol 600ml",
		Kategori: "Minuman",
		Harga:    3000,
	}, nil
}
func StartGRPCServer() {
	lis, err := net.Listen("tcp", ":50053")
	if err != nil {
		panic(fmt.Sprintf("gagal listen: %v", err))
	}
	grpcServer := grpc.NewServer()
	proto.RegisterProdukServiceServer(grpcServer, &ProdukServer{})
	log.Println("gRPC Produk Service running on port 50053")
	if err := grpcServer.Serve(lis); err != nil {
		panic(fmt.Sprintf("gagal serve: %v", err))
	}
}
