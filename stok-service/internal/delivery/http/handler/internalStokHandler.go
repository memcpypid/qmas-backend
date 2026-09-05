package handler

import (
	"net/http"
	"strings"
	"time"

	"stok-service/internal/config"
	"stok-service/internal/dto"
	"stok-service/internal/entity"
	"stok-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// InternalGetStokPenjualan - mirror of gRPC GetStokPenjualan untuk komunikasi HTTP antar service
// GET /internal/stok/penjualan?tanggal=YYYY-MM-DD
func (h *StokHandler) InternalGetStokPenjualan(c *gin.Context) {
	tanggalStr := c.Query("tanggal")
	tanggal, err := time.Parse("2006-01-02", tanggalStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tanggal tidak valid, format: YYYY-MM-DD"})
		return
	}

	dayStart := time.Date(tanggal.Year(), tanggal.Month(), tanggal.Day(), 0, 0, 0, 0, tanggal.Location())
	dayEnd := dayStart.Add(24 * time.Hour)

	var stokMasukList []entity.StokMasukHarian
	if err := config.DB.
		Where("tanggal >= ? AND tanggal < ?", dayStart, dayEnd).
		Order("stok_akhir_baik ASC").
		Find(&stokMasukList).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var stokKeluarList []entity.StokKeluarHarian
	if err := config.DB.
		Where("tanggal >= ? AND tanggal < ?", dayStart, dayEnd).
		Find(&stokKeluarList).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	stokKeluarMap := make(map[string]int)
	for _, sk := range stokKeluarList {
		key := sk.ProdukID.String() + "_" + sk.GudangID.String()
		stokKeluarMap[key] += sk.JmlPenjualan
	}

	result := make([]gin.H, 0, len(stokMasukList))
	for _, sm := range stokMasukList {
		key := sm.ProdukID.String() + "_" + sm.GudangID.String()
		result = append(result, gin.H{
			"id":              sm.ID.String(),
			"produk_id":       sm.ProdukID.String(),
			"gudang_id":       sm.GudangID.String(),
			"stok_akhir_baik": sm.StokAkhirBaik,
			"jml_penjualan":   stokKeluarMap[key],
		})
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"stok_penjualan": result}})
}

// InternalGetStokMasukHarian - mirror of gRPC GetStokMasukHarian untuk komunikasi HTTP antar service
// GET /internal/stok/masuk-harian?gudang_id=...&produk_id=...&tanggal=YYYY-MM-DD
func (h *StokHandler) InternalGetStokMasukHarian(c *gin.Context) {
	tanggalStr := c.Query("tanggal")
	tanggal, err := time.Parse("2006-01-02", tanggalStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "tanggal tidak valid, format: YYYY-MM-DD"})
		return
	}
	gudangID, err := uuid.Parse(c.Query("gudang_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "gudang_id tidak valid"})
		return
	}
	produkID, err := uuid.Parse(c.Query("produk_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "produk_id tidak valid"})
		return
	}

	dayStart2 := time.Date(tanggal.Year(), tanggal.Month(), tanggal.Day(), 0, 0, 0, 0, tanggal.Location())
	dayEnd2 := dayStart2.Add(24 * time.Hour)
	var stok entity.StokMasukHarian
	if err := config.DB.
		Preload("LogsMasuk").
		Where("gudang_id = ? AND produk_id = ? AND tanggal >= ? AND tanggal < ?", gudangID, produkID, dayStart2, dayEnd2).
		First(&stok).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "stok masuk harian tidak ditemukan"})
		return
	}

	logs := make([]gin.H, 0, len(stok.LogsMasuk))
	for _, l := range stok.LogsMasuk {
		logs = append(logs, gin.H{
			"id":                   l.ID.String(),
			"stok_masuk_harian_id": l.StokMasukHarianID.String(),
			"jam":                  l.Jam.Format("15:04:05"),
			"tipe":                 l.TipeMasuk,
			"jumlah":               l.Jumlah,
			"keterangan":           l.Keterangan,
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"id":               stok.ID.String(),
		"tanggal":          stok.Tanggal.Format("2006-01-02"),
		"gudang_id":        stok.GudangID.String(),
		"produk_id":        stok.ProdukID.String(),
		"jml_dari_pabrik":  stok.JmlDariPabrik,
		"jml_dari_mutasi":  stok.JmlDariMutasi,
		"retur_konsumen":   stok.ReturKonsumen,
		"stok_akhir_baik":  stok.StokAkhirBaik,
		"stok_akhir_rusak": stok.StokAkhirRusak,
		"total_stok_akhir": stok.TotalStokAkhir,
		"logs_masuk":       logs,
	}})
}

// InternalTransaksiStok - mirror of gRPC TransaksiStok untuk komunikasi HTTP antar service
// POST /internal/stok/transaksi
func (h *StokHandler) InternalTransaksiStok(c *gin.Context) {
	var req struct {
		GudangID   string `json:"gudang_id" binding:"required"`
		ProdukID   string `json:"produk_id" binding:"required"`
		Tanggal    string `json:"tanggal" binding:"required"`
		Jenis      string `json:"jenis" binding:"required"`
		Jumlah     int    `json:"jumlah" binding:"required"`
		Keterangan string `json:"keterangan"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}

	gudangID, err := uuid.Parse(req.GudangID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "gudang_id tidak valid"})
		return
	}
	produkID, err := uuid.Parse(req.ProdukID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "produk_id tidak valid"})
		return
	}
	if req.Jumlah <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "jumlah harus lebih dari 0"})
		return
	}
	ket := req.Keterangan
	operationKey := strings.TrimPrefix(req.Keterangan, "operation_key=")
	if operationKey == req.Keterangan {
		operationKey = ""
	}
	alreadyCompleted, err := h.svc.ClaimOperation(operationKey)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": err.Error()})
		return
	}
	if alreadyCompleted {
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "Transaksi stok sudah pernah diproses"})
		return
	}

	var errTx error
	switch req.Jenis {
	case "PENJUALAN":
		_, errTx = h.svc.CreateStokKeluar(dto.CreateStokKeluarInput{
			GudangID: gudangID, ProdukID: produkID, Tanggal: req.Tanggal,
			Tipe: entity.TipePenjualan, Jumlah: req.Jumlah,
			Keterangan: &ket, UserID: uuid.Nil.String(),
		})
	case "RETUR_KE_PABRIK":
		_, errTx = h.svc.CreateStokKeluar(dto.CreateStokKeluarInput{
			GudangID: gudangID, ProdukID: produkID, Tanggal: req.Tanggal,
			Tipe: entity.TipeReturRusakPabrik, Jumlah: req.Jumlah,
			Keterangan: &ket, UserID: uuid.Nil.String(),
		})
	case "CSR":
		_, errTx = h.svc.CreateStokKeluar(dto.CreateStokKeluarInput{
			GudangID: gudangID, ProdukID: produkID, Tanggal: req.Tanggal,
			Tipe: entity.TipeCSR, Jumlah: req.Jumlah,
			Keterangan: &ket, UserID: uuid.Nil.String(),
		})
	case "PROMO":
		_, errTx = h.svc.CreateStokKeluar(dto.CreateStokKeluarInput{
			GudangID: gudangID, ProdukID: produkID, Tanggal: req.Tanggal,
			Tipe: entity.TipePromo, Jumlah: req.Jumlah,
			Keterangan: &ket, UserID: uuid.Nil.String(),
		})
	case "MUTASI_KELUAR":
		_, errTx = h.svc.CreateStokKeluar(dto.CreateStokKeluarInput{
			GudangID: gudangID, ProdukID: produkID, Tanggal: req.Tanggal,
			Tipe: entity.TipeMutasiKeluar, Jumlah: req.Jumlah,
			Keterangan: &ket, UserID: uuid.Nil.String(),
		})
	case "RUSAK":
		_, errTx = h.svc.CreateStokKeluar(dto.CreateStokKeluarInput{
			GudangID: gudangID, ProdukID: produkID, Tanggal: req.Tanggal,
			Tipe: entity.TipeRusak, Jumlah: req.Jumlah,
			Keterangan: &ket, UserID: uuid.Nil.String(),
		})
	case "RETUR_KONSUMEN":
		_, errTx = h.svc.CreateStokMasuk(dto.CreateStokMasukInput{
			GudangID: req.GudangID, ProdukID: req.ProdukID, Tanggal: req.Tanggal,
			Tipe: entity.TipeReturKonsumen, Jumlah: req.Jumlah,
			Keterangan: &ket, UserID: uuid.Nil.String(),
		})
	case "MUTASI_MASUK":
		_, errTx = h.svc.CreateStokMasuk(dto.CreateStokMasukInput{
			GudangID: req.GudangID, ProdukID: req.ProdukID, Tanggal: req.Tanggal,
			Tipe: entity.TipeMutasiMasuk, Jumlah: req.Jumlah,
			Keterangan: &ket, UserID: uuid.Nil.String(),
		})
	case "MUTASI_BATAL":
		errTx = h.svc.BatalkanMutasi(req.GudangID, req.ProdukID, req.Jumlah, ket)
	case "PEMBELIAN_DARI_PABRIK":
		_, errTx = h.svc.CreateStokMasuk(dto.CreateStokMasukInput{
			GudangID: req.GudangID, ProdukID: req.ProdukID, Tanggal: req.Tanggal,
			Tipe: entity.TipeMasukPabrik, Jumlah: req.Jumlah,
			Keterangan: &ket, UserID: uuid.Nil.String(),
		})
	default:
		h.svc.ReleaseOperation(operationKey)
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "jenis transaksi tidak dikenali"})
		return
	}

	if errTx != nil {
		h.svc.ReleaseOperation(operationKey)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": errTx.Error()})
		return
	}
	if err := h.svc.CompleteOperation(operationKey); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": "gagal menyelesaikan idempotency ledger"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Transaksi stok berhasil"})
}

func (h *StokHandler) InternalTransferMutasi(c *gin.Context) {
	var req struct {
		OperationKey   string                 `json:"operation_key" binding:"required"`
		GudangAsalID   string                 `json:"gudang_asal_id" binding:"required,uuid"`
		GudangTujuanID string                 `json:"gudang_tujuan_id" binding:"required,uuid"`
		Items          []service.TransferItem `json:"items" binding:"required,min=1,dive"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
		return
	}
	if err := h.svc.TransferMutasi(req.OperationKey, req.GudangAsalID, req.GudangTujuanID, req.Items); err != nil {
		c.JSON(http.StatusConflict, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Transfer stok berhasil"})
}
