package grpcserver

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"sync"
	"time"

	"produk-service/internal/config"
	"produk-service/internal/entity"
	produkproto "produk-service/produk-service/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

// produkCacheTTL: produk data sangat jarang berubah — 5 menit aman untuk benchmark.
const produkCacheTTL = 5 * time.Minute

type cachedProdukResponse struct {
	resp      *produkproto.ProdukResponse
	expiresAt time.Time
}

var produkCache sync.Map // key: produk_id string → cachedProdukResponse

type ProdukServer struct {
	produkproto.UnimplementedProdukServiceServer
}

func (s *ProdukServer) GetProdukByID(ctx context.Context, req *produkproto.ProdukRequestByID) (*produkproto.ProdukResponse, error) {
	if v, ok := produkCache.Load(req.ProdukId); ok {
		c := v.(cachedProdukResponse)
		if time.Now().Before(c.expiresAt) {
			return c.resp, nil
		}
		produkCache.Delete(req.ProdukId)
	}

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
	resp := &produkproto.ProdukResponse{
		Id: p.ID.String(), Nama: p.Nama, KodeSku: p.KodeSKU, Kemasan: p.Kemasan,
		JumlahIsi: int32(p.JumlahIsi), Satuan: p.Satuan, Deskripsi: p.Deskripsi,
		Kategori: p.Kategori, Harga: p.Harga, FotoProduk: fotoURLs,
		CreatedAt: p.CreatedAt.String(), UpdatedAt: p.UpdatedAt.String(),
	}
	produkCache.Store(req.ProdukId, cachedProdukResponse{resp: resp, expiresAt: time.Now().Add(produkCacheTTL)})
	return resp, nil
}

func (s *ProdukServer) GetProdukByIDList(ctx context.Context, req *produkproto.ProdukRequestByIDList) (*produkproto.ProdukResponseList, error) {
	responseMap := make(map[string]*produkproto.ProdukResponse, len(req.ProdukId))
	var missIDs []string

	// Serve from cache first; collect cache misses
	for _, id := range req.ProdukId {
		if v, ok := produkCache.Load(id); ok {
			c := v.(cachedProdukResponse)
			if time.Now().Before(c.expiresAt) {
				responseMap[id] = c.resp
				continue
			}
			produkCache.Delete(id)
		}
		missIDs = append(missIDs, id)
	}

	if len(missIDs) > 0 {
		var list []entity.Produk
		if err := config.DB.Preload("FotoProduk").Where("id IN ?", missIDs).Find(&list).Error; err != nil {
			return nil, status.Errorf(codes.Internal, "Gagal: %v", err)
		}
		for _, p := range list {
			var fotoURLs []string
			for _, f := range p.FotoProduk {
				fotoURLs = append(fotoURLs, f.URL)
			}
			resp := &produkproto.ProdukResponse{
				Id: p.ID.String(), Nama: p.Nama, KodeSku: p.KodeSKU, Kemasan: p.Kemasan,
				JumlahIsi: int32(p.JumlahIsi), Satuan: p.Satuan, Deskripsi: p.Deskripsi,
				Kategori: p.Kategori, Harga: p.Harga, FotoProduk: fotoURLs,
			}
			responseMap[p.ID.String()] = resp
			produkCache.Store(p.ID.String(), cachedProdukResponse{resp: resp, expiresAt: time.Now().Add(produkCacheTTL)})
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
