package grpcserver

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"

	"produk-service/config"
	"produk-service/model"
	"produk-service/produk-service/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type ProdukServer struct {
	proto.UnimplementedProdukServiceServer
}

func (s *ProdukServer) GetProdukByID(ctx context.Context, req *proto.ProdukRequestByID) (*proto.ProdukResponse, error) {
	var produk model.Produk

	if err := config.DB.Preload("FotoProduk", "is_utama = ?", true).First(&produk, "id = ?", req.ProdukId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "Produk tidak ditemukan")
		}
		return nil, status.Errorf(codes.Internal, "Gagal mengambil data produk: %v", err)
	}

	var fotoURLs []string
	for _, f := range produk.FotoProduk {
		fotoURLs = append(fotoURLs, f.URL)
	}

	return &proto.ProdukResponse{
		Id:         produk.ID.String(),
		Nama:       produk.Nama,
		KodeSku:    produk.KodeSKU,
		Kemasan:    produk.Kemasan,
		JumlahIsi:  int32(produk.JumlahIsi),
		Satuan:     produk.Satuan,
		Deskripsi:  produk.Deskripsi,
		Kategori:   produk.Kategori,
		Harga:      produk.Harga,
		FotoProduk: fotoURLs,
		CreatedAt:  produk.CreatedAt.String(),
		UpdatedAt:  produk.UpdatedAt.String(),
	}, nil
}

func (s *ProdukServer) GetProdukByIDList(ctx context.Context, req *proto.ProdukRequestByIDList) (*proto.ProdukResponseList, error) {
	var produks []model.Produk
	if err := config.DB.Preload("FotoProduk").Where("id IN ?", req.ProdukId).Find(&produks).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "Gagal mengambil data produk: %v", err)
	}
	responseMap := make(map[string]*proto.ProdukResponse)
	for _, p := range produks {
		var fotoURLs []string
		for _, f := range p.FotoProduk {
			fotoURLs = append(fotoURLs, f.URL)
		}
		responseMap[p.ID.String()] = &proto.ProdukResponse{
			Id:         p.ID.String(),
			Nama:       p.Nama,
			KodeSku:    p.KodeSKU,
			Kemasan:    p.Kemasan,
			JumlahIsi:  int32(p.JumlahIsi),
			Satuan:     p.Satuan,
			Deskripsi:  p.Deskripsi,
			Kategori:   p.Kategori,
			Harga:      p.Harga,
			FotoProduk: fotoURLs,
			CreatedAt:  p.CreatedAt.String(),
			UpdatedAt:  p.UpdatedAt.String(),
		}
	}
	return &proto.ProdukResponseList{Produk: responseMap}, nil
}

func StartGRPCServerProduk() {
	lis, err := net.Listen("tcp", os.Getenv("GRPC_PRODUK"))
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
