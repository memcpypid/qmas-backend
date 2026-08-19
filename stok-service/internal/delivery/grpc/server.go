package grpcserver

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"stok-service/internal/config"
	"stok-service/internal/entity"
	"stok-service/stok-service/proto"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type StokServer struct {
	proto.UnimplementedStokServiceServer
}

// === GetStokMasukHarian ===
func (s *StokServer) GetStokMasukHarian(ctx context.Context, req *proto.StokQueryRequest) (*proto.StokMasukHarianResponse, error) {
	tanggal, _ := time.Parse("2006-01-02", req.Tanggal)
	gudangID, _ := uuid.Parse(req.GudangId)
	produkID, _ := uuid.Parse(req.ProdukId)

	var stok entity.StokMasukHarian
	if err := config.DB.
		Preload("LogsMasuk").
		Where("gudang_id = ? AND produk_id = ? AND tanggal = ?", gudangID, produkID, tanggal).
		First(&stok).Error; err != nil {
		return nil, err
	}

	resp := &proto.StokMasukHarianResponse{
		Id:             stok.ID.String(),
		Tanggal:        stok.Tanggal.Format("2006-01-02"),
		GudangId:       stok.GudangID.String(),
		ProdukId:       stok.ProdukID.String(),
		JmlDariPabrik:  int32(stok.JmlDariPabrik),
		JmlDariMutasi:  int32(stok.JmlDariMutasi),
		ReturKonsumen:  int32(stok.ReturKonsumen),
		StokAkhirBaik:  int32(stok.StokAkhirBaik),
		StokAkhirRusak: int32(stok.StokAkhirRusak),
		TotalStokAkhir: int32(stok.TotalStokAkhir),
		CreatedAt:      stok.CreatedAt.Format(time.RFC3339),
		UpdatedAt:      stok.UpdatedAt.Format(time.RFC3339),
	}
	for _, l := range stok.LogsMasuk {
		resp.LogsMasuk = append(resp.LogsMasuk, &proto.LogStokMasuk{
			Id:                l.ID.String(),
			StokMasukHarianId: l.StokMasukHarianID.String(),
			Jam:               l.Jam.Format("15:04:05"),
			Tipe:              l.TipeMasuk,
			Jumlah:            int32(l.Jumlah),
			Keterangan:        l.Keterangan,
			MutasiStokId:      l.MutasiStokID.String(),
			UserId:            l.UserID.String(),
		})
	}
	return resp, nil
}

// === GetStokKeluarHarian ===
func (s *StokServer) GetStokKeluarHarian(ctx context.Context, req *proto.StokQueryRequest) (*proto.StokKeluarHarianResponse, error) {
	tanggal, _ := time.Parse("2006-01-02", req.Tanggal)
	gudangID, _ := uuid.Parse(req.GudangId)
	produkID, _ := uuid.Parse(req.ProdukId)

	var stok entity.StokKeluarHarian
	if err := config.DB.
		Preload("LogsKeluar").
		Where("gudang_id = ? AND produk_id = ? AND tanggal = ?", gudangID, produkID, tanggal).
		First(&stok).Error; err != nil {
		return nil, err
	}

	resp := &proto.StokKeluarHarianResponse{
		Id:            stok.ID.String(),
		Tanggal:       stok.Tanggal.Format("2006-01-02"),
		GudangId:      stok.GudangID.String(),
		ProdukId:      stok.ProdukID.String(),
		JmlPenjualan:  int32(stok.JmlPenjualan),
		JmlMutasi:     int32(stok.JmlMutasiKeluar),
		Csr:           int32(stok.CSR),
		Promo:         int32(stok.Promo),
		Rusak:         int32(stok.Rusak),
		ReturKePabrik: int32(stok.ReturKePabrik),
		CreatedAt:     stok.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     stok.UpdatedAt.Format(time.RFC3339),
	}
	for _, l := range stok.LogsKeluar {
		resp.LogsKeluar = append(resp.LogsKeluar, &proto.LogStokKeluar{
			Id:                 l.ID.String(),
			StokKeluarHarianId: l.StokKeluarHarianID.String(),
			Jam:                l.Jam.Format("15:04:05"),
			Tipe:               l.TipeKeluar,
			Jumlah:             int32(l.Jumlah),
			Keterangan:         l.Keterangan,
			MutasiStokId:       l.MutasiStokID.String(),
			UserId:             l.UserID.String(),
		})
	}
	return resp, nil
}

// === GetStokMasukList ===
func (s *StokServer) GetStokMasukList(ctx context.Context, req *proto.StokQueryRequest) (*proto.ListStokMasukResponse, error) {
	tanggal, _ := time.Parse("2006-01-02", req.Tanggal)
	gudangID, _ := uuid.Parse(req.GudangId)
	produkID, _ := uuid.Parse(req.ProdukId)

	var stok []entity.StokMasukHarian
	if err := config.DB.
		Preload("LogsMasuk").
		Where("gudang_id = ? AND produk_id = ? AND tanggal = ?", gudangID, produkID, tanggal).
		Find(&stok).Error; err != nil {
		return nil, err
	}

	resp := &proto.ListStokMasukResponse{}
	for _, sIn := range stok {
		resp.Data = append(resp.Data, &proto.StokMasukHarianResponse{
			Id:             sIn.ID.String(),
			Tanggal:        sIn.Tanggal.Format("2006-01-02"),
			GudangId:       sIn.GudangID.String(),
			ProdukId:       sIn.ProdukID.String(),
			JmlDariPabrik:  int32(sIn.JmlDariPabrik),
			JmlDariMutasi:  int32(sIn.JmlDariMutasi),
			ReturKonsumen:  int32(sIn.ReturKonsumen),
			StokAkhirBaik:  int32(sIn.StokAkhirBaik),
			StokAkhirRusak: int32(sIn.StokAkhirRusak),
			TotalStokAkhir: int32(sIn.TotalStokAkhir),
			CreatedAt:      sIn.CreatedAt.Format(time.RFC3339),
			UpdatedAt:      sIn.UpdatedAt.Format(time.RFC3339),
		})
	}
	return resp, nil
}

// === GetStokKeluarList ===
func (s *StokServer) GetStokKeluarList(ctx context.Context, req *proto.StokQueryRequest) (*proto.ListStokKeluarResponse, error) {
	tanggal, _ := time.Parse("2006-01-02", req.Tanggal)
	gudangID, _ := uuid.Parse(req.GudangId)
	produkID, _ := uuid.Parse(req.ProdukId)

	var stok []entity.StokKeluarHarian
	if err := config.DB.
		Preload("LogsKeluar").
		Where("gudang_id = ? AND produk_id = ? AND tanggal = ?", gudangID, produkID, tanggal).
		Find(&stok).Error; err != nil {
		return nil, err
	}

	resp := &proto.ListStokKeluarResponse{}
	for _, sOut := range stok {
		resp.Data = append(resp.Data, &proto.StokKeluarHarianResponse{
			Id:            sOut.ID.String(),
			Tanggal:       sOut.Tanggal.Format("2006-01-02"),
			GudangId:      sOut.GudangID.String(),
			ProdukId:      sOut.ProdukID.String(),
			JmlPenjualan:  int32(sOut.JmlPenjualan),
			JmlMutasi:     int32(sOut.JmlMutasiKeluar),
			Csr:           int32(sOut.CSR),
			Promo:         int32(sOut.Promo),
			Rusak:         int32(sOut.Rusak),
			ReturKePabrik: int32(sOut.ReturKePabrik),
			CreatedAt:     sOut.CreatedAt.Format(time.RFC3339),
			UpdatedAt:     sOut.UpdatedAt.Format(time.RFC3339),
		})
	}
	return resp, nil
}

// === GetStokPenjualan ===
func (s *StokServer) GetStokPenjualan(ctx context.Context, req *proto.StokPenjualanRequest) (*proto.StokPenjualanResponseList, error) {
	tanggal, err := time.Parse("2006-01-02", req.Tanggal)
	if err != nil {
		return &proto.StokPenjualanResponseList{}, err
	}

	// === Ambil stok masuk harian ===
	var stokMasukList []entity.StokMasukHarian
	if err := config.DB.
		Where("DATE(tanggal) = ? ", tanggal.Format("2006-01-02")).
		Order("stok_akhir_baik ASC").
		Find(&stokMasukList).Error; err != nil {
		return &proto.StokPenjualanResponseList{}, err
	}

	// === Ambil stok keluar harian ===
	var stokKeluarList []entity.StokKeluarHarian
	if err := config.DB.
		Where("DATE(tanggal) = ?", tanggal.Format("2006-01-02")).
		Find(&stokKeluarList).Error; err != nil {
		return &proto.StokPenjualanResponseList{}, err
	}

	// === Index stok keluar berdasarkan produk_id + gudang_id ===
	stokKeluarMap := make(map[string]int32)
	for _, sk := range stokKeluarList {
		key := sk.ProdukID.String() + "_" + sk.GudangID.String()
		stokKeluarMap[key] += int32(sk.JmlPenjualan)
	}

	// === Build response ===
	response := &proto.StokPenjualanResponseList{}
	for _, sm := range stokMasukList {
		key := sm.ProdukID.String() + "_" + sm.GudangID.String()

		response.StokPenjualan = append(response.StokPenjualan, &proto.StokPenjualanResponse{
			Id:            sm.ID.String(),
			ProdukId:      sm.ProdukID.String(),
			GudangId:      sm.GudangID.String(),
			StokAkhirBaik: int32(sm.StokAkhirBaik),
			JmlPenjualan:  stokKeluarMap[key], // ambil stok keluar sesuai produk_id + gudang_id
		})
	}

	return response, nil
}
func StartGRPCServerStok() {
	lis, err := net.Listen("tcp", os.Getenv("GRPC_STOK"))
	if err != nil {
		panic(fmt.Sprintf("gagal listen: %v", err))
	}
	grpcServer := grpc.NewServer()
	proto.RegisterStokServiceServer(grpcServer, &StokServer{})
	reflection.Register(grpcServer)
	log.Println("gRPC Stok Service running on port 50054")
	if err := grpcServer.Serve(lis); err != nil {
		panic(fmt.Sprintf("gagal serve: %v", err))
	}
}
