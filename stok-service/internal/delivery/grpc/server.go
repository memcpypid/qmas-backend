package grpcserver

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"

	"stok-service/internal/config"
	"stok-service/internal/dto"
	"stok-service/internal/entity"
	"stok-service/internal/service"
	"stok-service/stok-service/proto"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type StokServer struct {
	proto.UnimplementedStokServiceServer
	svc service.StokService
}

// uuidPtrStr mengonversi *uuid.UUID nullable ke string dengan aman — String()
// dipanggil langsung pada pointer nil akan panic (SIGSEGV), padahal
// MutasiStokID/UserID di LogStokMasuk & LogStokKeluar memang nullable
// (kolom tidak selalu diisi, mis. transaksi PROMO/RUSAK/MUTASI_MASUK yang
// tidak menyertakan mutasi_stok_id).
func uuidPtrStr(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}

// === GetStokMasukHarian ===
func (s *StokServer) GetStokMasukHarian(ctx context.Context, req *proto.StokQueryRequest) (*proto.StokMasukHarianResponse, error) {
	tanggal, _ := time.Parse("2006-01-02", req.Tanggal)
	gudangID, _ := uuid.Parse(req.GudangId)
	produkID, _ := uuid.Parse(req.ProdukId)

	dayStart := time.Date(tanggal.Year(), tanggal.Month(), tanggal.Day(), 0, 0, 0, 0, tanggal.Location())
	dayEnd := dayStart.Add(24 * time.Hour)
	var stok entity.StokMasukHarian
	if err := config.DB.
		Preload("LogsMasuk").
		Where("gudang_id = ? AND produk_id = ? AND tanggal >= ? AND tanggal < ?", gudangID, produkID, dayStart, dayEnd).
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
			MutasiStokId:      uuidPtrStr(l.MutasiStokID),
			UserId:            uuidPtrStr(l.UserID),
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
			MutasiStokId:       uuidPtrStr(l.MutasiStokID),
			UserId:             uuidPtrStr(l.UserID),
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

	dayStart := time.Date(tanggal.Year(), tanggal.Month(), tanggal.Day(), 0, 0, 0, 0, tanggal.Location())
	dayEnd := dayStart.Add(24 * time.Hour)

	// === Ambil stok masuk harian ===
	var stokMasukList []entity.StokMasukHarian
	if err := config.DB.
		Where("tanggal >= ? AND tanggal < ?", dayStart, dayEnd).
		Order("stok_akhir_baik ASC").
		Find(&stokMasukList).Error; err != nil {
		return &proto.StokPenjualanResponseList{}, err
	}

	// === Ambil stok keluar harian ===
	var stokKeluarList []entity.StokKeluarHarian
	if err := config.DB.
		Where("tanggal >= ? AND tanggal < ?", dayStart, dayEnd).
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

// === TransaksiStok ===
func (s *StokServer) TransaksiStok(ctx context.Context, req *proto.TransaksiStokRequest) (*proto.TransaksiStokResponse, error) {
	operationKey := strings.TrimPrefix(req.Keterangan, "operation_key=")
	if operationKey == req.Keterangan {
		operationKey = ""
	}
	alreadyCompleted, err := s.svc.ClaimOperation(operationKey)
	if err != nil {
		return &proto.TransaksiStokResponse{Success: false, Message: err.Error()}, nil
	}
	if alreadyCompleted {
		return &proto.TransaksiStokResponse{Success: true, Message: "Transaksi stok sudah pernah diproses"}, nil
	}
	failed := true
	defer func() {
		if failed {
			_ = s.svc.ReleaseOperation(operationKey)
		}
	}()
	gudangID, err := uuid.Parse(req.GudangId)
	if err != nil {
		return &proto.TransaksiStokResponse{Success: false, Message: "gudang_id tidak valid"}, nil
	}
	produkID, err := uuid.Parse(req.ProdukId)
	if err != nil {
		return &proto.TransaksiStokResponse{Success: false, Message: "produk_id tidak valid"}, nil
	}

	keterangan := req.Keterangan

	switch req.Jenis {
	case proto.JenisTransaksi_PENJUALAN:
		if _, err := s.svc.CreateStokKeluar(dto.CreateStokKeluarInput{
			GudangID: gudangID, ProdukID: produkID, Tanggal: req.Tanggal,
			Tipe: entity.TipePenjualan, Jumlah: int(req.Jumlah),
			Keterangan: &keterangan, UserID: uuid.Nil.String(),
		}); err != nil {
			return &proto.TransaksiStokResponse{Success: false, Message: err.Error()}, nil
		}
	case proto.JenisTransaksi_RETUR_KE_PABRIK:
		if _, err := s.svc.CreateStokKeluar(dto.CreateStokKeluarInput{
			GudangID: gudangID, ProdukID: produkID, Tanggal: req.Tanggal,
			Tipe: entity.TipeReturRusakPabrik, Jumlah: int(req.Jumlah),
			Keterangan: &keterangan, UserID: uuid.Nil.String(),
		}); err != nil {
			return &proto.TransaksiStokResponse{Success: false, Message: err.Error()}, nil
		}
	case proto.JenisTransaksi_CSR:
		if _, err := s.svc.CreateStokKeluar(dto.CreateStokKeluarInput{
			GudangID: gudangID, ProdukID: produkID, Tanggal: req.Tanggal,
			Tipe: entity.TipeCSR, Jumlah: int(req.Jumlah),
			Keterangan: &keterangan, UserID: uuid.Nil.String(),
		}); err != nil {
			return &proto.TransaksiStokResponse{Success: false, Message: err.Error()}, nil
		}
	case proto.JenisTransaksi_PROMO:
		if _, err := s.svc.CreateStokKeluar(dto.CreateStokKeluarInput{
			GudangID: gudangID, ProdukID: produkID, Tanggal: req.Tanggal,
			Tipe: entity.TipePromo, Jumlah: int(req.Jumlah),
			Keterangan: &keterangan, UserID: uuid.Nil.String(),
		}); err != nil {
			return &proto.TransaksiStokResponse{Success: false, Message: err.Error()}, nil
		}
	case proto.JenisTransaksi_MUTASI_KELUAR:
		if _, err := s.svc.CreateStokKeluar(dto.CreateStokKeluarInput{
			GudangID: gudangID, ProdukID: produkID, Tanggal: req.Tanggal,
			Tipe: entity.TipeMutasiKeluar, Jumlah: int(req.Jumlah),
			Keterangan: &keterangan, UserID: uuid.Nil.String(),
		}); err != nil {
			return &proto.TransaksiStokResponse{Success: false, Message: err.Error()}, nil
		}
	case proto.JenisTransaksi_RUSAK:
		if _, err := s.svc.CreateStokKeluar(dto.CreateStokKeluarInput{
			GudangID: gudangID, ProdukID: produkID, Tanggal: req.Tanggal,
			Tipe: entity.TipeRusak, Jumlah: int(req.Jumlah),
			Keterangan: &keterangan, UserID: uuid.Nil.String(),
		}); err != nil {
			return &proto.TransaksiStokResponse{Success: false, Message: err.Error()}, nil
		}
	case proto.JenisTransaksi_RETUR_KONSUMEN:
		if _, err := s.svc.CreateStokMasuk(dto.CreateStokMasukInput{
			GudangID: req.GudangId, ProdukID: req.ProdukId, Tanggal: req.Tanggal,
			Tipe: entity.TipeReturKonsumen, Jumlah: int(req.Jumlah),
			Keterangan: &keterangan, UserID: uuid.Nil.String(),
		}); err != nil {
			return &proto.TransaksiStokResponse{Success: false, Message: err.Error()}, nil
		}
	case proto.JenisTransaksi_MUTASI_MASUK:
		if _, err := s.svc.CreateStokMasuk(dto.CreateStokMasukInput{
			GudangID: req.GudangId, ProdukID: req.ProdukId, Tanggal: req.Tanggal,
			Tipe: entity.TipeMutasiMasuk, Jumlah: int(req.Jumlah),
			Keterangan: &keterangan, UserID: uuid.Nil.String(),
		}); err != nil {
			return &proto.TransaksiStokResponse{Success: false, Message: err.Error()}, nil
		}
	case proto.JenisTransaksi_PEMBELIAN_DARI_PABRIK:
		if _, err := s.svc.CreateStokMasuk(dto.CreateStokMasukInput{
			GudangID: req.GudangId, ProdukID: req.ProdukId, Tanggal: req.Tanggal,
			Tipe: entity.TipeMasukPabrik, Jumlah: int(req.Jumlah),
			Keterangan: &keterangan, UserID: uuid.Nil.String(),
		}); err != nil {
			return &proto.TransaksiStokResponse{Success: false, Message: err.Error()}, nil
		}
	default:
		return &proto.TransaksiStokResponse{Success: false, Message: "jenis transaksi tidak dikenali"}, nil
	}

	// The stock mutation has committed. From this point the ledger must remain
	// PROCESSING on failure so a retry cannot apply the mutation twice.
	failed = false
	if err := s.svc.CompleteOperation(operationKey); err != nil {
		return &proto.TransaksiStokResponse{Success: false, Message: "gagal menyelesaikan idempotency ledger"}, nil
	}
	return &proto.TransaksiStokResponse{Success: true, Message: "Transaksi stok berhasil"}, nil
}

func StartGRPCServerStok(stokSvc service.StokService) {
	lis, err := net.Listen("tcp", os.Getenv("GRPC_STOK"))
	if err != nil {
		panic(fmt.Sprintf("gagal listen: %v", err))
	}
	grpcServer := grpc.NewServer()
	proto.RegisterStokServiceServer(grpcServer, &StokServer{svc: stokSvc})
	reflection.Register(grpcServer)
	log.Println("gRPC Stok Service running on port 50054")
	if err := grpcServer.Serve(lis); err != nil {
		panic(fmt.Sprintf("gagal serve: %v", err))
	}
}
