package httpdelivery

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mutasi-stok-service/internal/config"
	"mutasi-stok-service/internal/entity"
)

// InternalGetMutasiRange — endpoint internal khusus dikonsumsi statistik-
// service, menggantikan raw SQL JOIN lintas-database ke tabel mutasi_stoks.
// CATATAN: query lama di statistik-service memakai kolom "created_by_id" dan
// "tipe_mutasi" yang TIDAK ADA di skema mutasi_stoks yang sebenarnya (field
// asli: user_id, status) — kemungkinan sisa referensi skema monolith lama.
// Endpoint ini mengembalikan data mentah sesuai skema aktual; pemetaan field
// (mis. "activity" fallback ke label statis) dilakukan di statistik-service.
//
// GET /internal/mutasi/range?gudang_ids=a,b,c&start=YYYY-MM-DD&end=YYYY-MM-DD
// gudang_ids dicocokkan terhadap gudang_asal_id ATAU gudang_tujuan_id.
func InternalGetMutasiRange(c *gin.Context) {
	rawGudang := c.Query("gudang_ids")
	if rawGudang == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "gudang_ids wajib diisi"})
		return
	}
	parts := strings.Split(rawGudang, ",")
	gudangIDs := make([]uuid.UUID, 0, len(parts))
	for _, p := range parts {
		id, err := uuid.Parse(strings.TrimSpace(p))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "gudang_ids mengandung UUID tidak valid: " + p})
			return
		}
		gudangIDs = append(gudangIDs, id)
	}

	start, err := time.Parse("2006-01-02", c.Query("start"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start tidak valid, format: YYYY-MM-DD"})
		return
	}
	end, err := time.Parse("2006-01-02", c.Query("end"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "end tidak valid, format: YYYY-MM-DD"})
		return
	}
	end = time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, end.Location()).Add(24 * time.Hour)

	var list []entity.MutasiStok
	if err := config.GormDB.
		Where("(gudang_asal_id IN ? OR gudang_tujuan_id IN ?) AND tanggal >= ? AND tanggal < ?",
			gudangIDs, gudangIDs, start, end).
		Order("created_at DESC").
		Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": list})
}
