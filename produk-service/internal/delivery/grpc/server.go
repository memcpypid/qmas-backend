package grpcserver

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"produk-service/internal/config"
	"produk-service/internal/entity"
	produkproto "produk-service/produk-service/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type ProdukServer struct {
	produkproto.UnimplementedProdukServiceServer
}

func (s *ProdukServer) GetProdukByID(ctx context.Context, req *produkproto.ProdukRequestByID) (*produkproto.ProdukResponse, error) {
	var p entity.Produk
	if err := config.DB.Preload("FotoProduk", "is_utama = ?", true).First(&p, "id = ?", req.ProdukId).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Errorf(codes.NotFound, "Produk tidak ditemukan")
		}
		return nil, status.Errorf(codes.Internal, "Gagal: %v", err)
	}
	var fotoURLs []string
	for _, f := range p.FotoProduk {
		fotoURLs = append(fotoURLs, f.URL)
	}
	return &produkproto.ProdukResponse{
		Id: p.ID.String(), Nama: p.Nama, KodeSku: p.KodeSKU, Kemasan: p.Kemasan,
		JumlahIsi: int32(p.JumlahIsi), Satuan: p.Satuan, Deskripsi: p.Deskripsi,
		Kategori: p.Kategori, Harga: p.Harga, FotoProduk: fotoURLs,
		CreatedAt: p.CreatedAt.String(), UpdatedAt: p.UpdatedAt.String(),
	}, nil
}

func (s *ProdukServer) GetProdukByIDList(ctx context.Context, req *produkproto.ProdukRequestByIDList) (*produkproto.ProdukResponseList, error) {
	var list []entity.Produk
	if err := config.DB.Preload("FotoProduk").Where("id IN ?", req.ProdukId).Find(&list).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "Gagal: %v", err)
	}
	responseMap := make(map[string]*produkproto.ProdukResponse)
	for _, p := range list {
		var fotoURLs []string
		for _, f := range p.FotoProduk {
			fotoURLs = append(fotoURLs, f.URL)
		}
		responseMap[p.ID.String()] = &produkproto.ProdukResponse{
			Id: p.ID.String(), Nama: p.Nama, KodeSku: p.KodeSKU, Kemasan: p.Kemasan,
			JumlahIsi: int32(p.JumlahIsi), Satuan: p.Satuan, Deskripsi: p.Deskripsi,
			Kategori: p.Kategori, Harga: p.Harga, FotoProduk: fotoURLs,
		}
	}
	return &produkproto.ProdukResponseList{Produk: responseMap}, nil
}

func StartGRPCServer() {
	lis, err := net.Listen("tcp", os.Getenv("GRPC_PRODUK"))
	if err != nil {
		panic(fmt.Sprintf("gagal listen: %v", err))
	}
	srv := grpc.NewServer()
	produkproto.RegisterProdukServiceServer(srv, &ProdukServer{})
	reflection.Register(srv)
	log.Println("gRPC Produk Service running on", os.Getenv("GRPC_PRODUK"))
	if err := srv.Serve(lis); err != nil {
		panic(fmt.Sprintf("gagal serve: %v", err))
	}
}
