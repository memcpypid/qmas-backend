package handler

import (
	"net/http"
	"strings"
	"time"

	"stok-service/internal/config"
	"stok-service/internal/entity"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Endpoint internal khusus dikonsumsi statistik-service — menggantikan raw SQL
// JOIN lintas-database yang sebelumnya langsung baca tabel stok_masuk_harians/
// stok_keluar_harians milik stok-service. Data mentah dikembalikan, agregasi
// (SUM/GROUP BY per tanggal/produk) dilakukan di sisi statistik-service.

func parseGudangIDs(c *gin.Context) ([]uuid.UUID, bool) {
	raw := c.Query("gudang_ids")
	if raw == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "gudang_ids wajib diisi (comma-separated)"})
		return nil, false
	}
	parts := strings.Split(raw, ",")
	ids := make([]uuid.UUID, 0, len(parts))
	for _, p := range parts {
		id, err := uuid.Parse(strings.TrimSpace(p))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "gudang_ids mengandung UUID tidak valid: " + p})
			return nil, false
		}
		ids = append(ids, id)
	}
	return ids, true
}

func parseDateRange(c *gin.Context) (time.Time, time.Time, bool) {
	startStr := c.Query("start")
	endStr := c.Query("end")
	start, err := time.Parse("2006-01-02", startStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start tidak valid, format: YYYY-MM-DD"})
		return time.Time{}, time.Time{}, false
	}
	end, err := time.Parse("2006-01-02", endStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "end tidak valid, format: YYYY-MM-DD"})
		return time.Time{}, time.Time{}, false
	}
	// end bersifat inklusif — dorong ke awal hari berikutnya untuk perbandingan "<"
	end = time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, end.Location()).Add(24 * time.Hour)
	return start, end, true
}

// GET /internal/stok/masuk-range?gudang_ids=a,b,c&start=YYYY-MM-DD&end=YYYY-MM-DD
func (h *StokHandler) InternalGetStokMasukRange(c *gin.Context) {
	gudangIDs, ok := parseGudangIDs(c)
	if !ok {
		return
	}
	start, end, ok := parseDateRange(c)
	if !ok {
		return
	}
	var list []entity.StokMasukHarian
	if err := config.DB.
		Where("gudang_id IN ? AND tanggal >= ? AND tanggal < ?", gudangIDs, start, end).
		Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

// GET /internal/stok/keluar-range?gudang_ids=a,b,c&start=YYYY-MM-DD&end=YYYY-MM-DD
func (h *StokHandler) InternalGetStokKeluarRange(c *gin.Context) {
	gudangIDs, ok := parseGudangIDs(c)
	if !ok {
		return
	}
	start, end, ok := parseDateRange(c)
	if !ok {
		return
	}
	var list []entity.StokKeluarHarian
	if err := config.DB.
		Where("gudang_id IN ? AND tanggal >= ? AND tanggal < ?", gudangIDs, start, end).
		Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}

// GET /internal/stok/masuk-latest?gudang_ids=a,b,c
// Baris stok_masuk_harians TERBARU per (gudang_id, produk_id) — dipakai untuk
// low-stock alert (butuh stok_akhir_baik paling mutakhir, bukan agregat).
func (h *StokHandler) InternalGetStokMasukLatest(c *gin.Context) {
	gudangIDs, ok := parseGudangIDs(c)
	if !ok {
		return
	}
	var list []entity.StokMasukHarian
	if err := config.DB.
		Where("gudang_id IN ? AND (gudang_id, produk_id, tanggal) IN (?)", gudangIDs,
			config.DB.Model(&entity.StokMasukHarian{}).
				Select("gudang_id, produk_id, MAX(tanggal)").
				Where("gudang_id IN ?", gudangIDs).
				Group("gudang_id, produk_id")).
		Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}
