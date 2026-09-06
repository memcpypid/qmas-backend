package handler

import (
	"net/http"
	"strings"
	"time"

	"order-service/internal/config"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// InternalStatistikHandler — endpoint internal khusus dikonsumsi statistik-
// service, menggantikan raw SQL JOIN lintas-database (orders JOIN order_items)
// yang sebelumnya langsung baca tabel milik order-service dari service lain.

type OrderItemRow struct {
	OrderID    uuid.UUID `json:"order_id"`
	GudangID   uuid.UUID `json:"gudang_id"`
	ProdukID   uuid.UUID `json:"produk_id"`
	Jumlah     int       `json:"jumlah"`
	Harga      float64   `json:"harga"`
	TotalHarga float64   `json:"total_harga_order"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// GET /internal/order/items-range?gudang_ids=a,b,c&start=YYYY-MM-DD&end=YYYY-MM-DD&statuses=SELESAI,DIKIRIM
// statuses opsional — kalau kosong, semua status disertakan.
func InternalGetOrderItemsRange(c *gin.Context) {
	rawGudang := c.Query("gudang_ids")
	if rawGudang == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "gudang_ids wajib diisi"})
		return
	}
	gudangParts := strings.Split(rawGudang, ",")
	gudangIDs := make([]uuid.UUID, 0, len(gudangParts))
	for _, p := range gudangParts {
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

	q := config.DB.Table("order_items oi").
		Select("oi.order_id, oi.gudang_id, oi.produk_id, oi.jumlah, oi.harga, o.total_harga, o.status, o.created_at").
		Joins("JOIN orders o ON o.id = oi.order_id").
		Where("oi.gudang_id IN ? AND o.created_at >= ? AND o.created_at < ?", gudangIDs, start, end)

	if statusesRaw := c.Query("statuses"); statusesRaw != "" {
		statuses := strings.Split(statusesRaw, ",")
		q = q.Where("o.status IN ?", statuses)
	}

	var rows []OrderItemRow
	if err := q.Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows})
}
