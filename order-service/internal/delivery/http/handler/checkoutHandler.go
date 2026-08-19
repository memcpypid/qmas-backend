package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"order-service/internal/config"
	"order-service/internal/utils"
	"order-service/pkg/response"
	"time"

	produkproto "order-service/produk-service/proto"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type CheckoutItem struct {
	ProdukID        string  `json:"produk_id"`
	NamaProduk      string  `json:"nama_produk"`
	GudangID        string  `json:"gudang_id"`
	NamaGudang      string  `json:"nama_gudang"`
	Quantity        int     `json:"quantity"`
	KeranjangID     *string `json:"keranjang_id,omitempty"`
	KeranjangItemID *string `json:"keranjang_item_id,omitempty"`
}

type CheckoutRedisItem struct {
	ProdukID        string  `json:"produk_id"`
	NamaProduk      string  `json:"nama_produk"`
	KodeSKU         string  `json:"kode_sku"`
	Kemasan         string  `json:"kemasan"`
	Satuan          string  `json:"satuan"`
	JumlahIsi       int32   `json:"jumlah_isi"`
	Kategori        string  `json:"kategori"`
	FotoProduk      []string `json:"foto_produk"`
	GudangID        string  `json:"gudang_id"`
	NamaGudang      string  `json:"nama_gudang"`
	Quantity        int     `json:"quantity"`
	Harga           float64 `json:"harga"`
	Subtotal        float64 `json:"subtotal"`
	KeranjangID     *string `json:"keranjang_id,omitempty"`
	KeranjangItemID *string `json:"keranjang_item_id,omitempty"`
}

type CheckoutHandler struct {
	logger *zap.Logger
}

func NewCheckoutHandler(logger *zap.Logger) *CheckoutHandler {
	return &CheckoutHandler{logger: logger}
}

func (h *CheckoutHandler) CreateCheckout(c *gin.Context) {
	userID, _ := c.Get("userID")
	uid := userID.(string)

	var items []CheckoutItem
	if err := c.ShouldBindJSON(&items); err != nil {
		response.Error(c, http.StatusBadRequest, "Payload tidak valid!", err.Error())
		return
	}

	// Kumpulkan produk IDs untuk query batch ke produk-service via gRPC
	produkIDs := make([]string, len(items))
	for i, it := range items {
		produkIDs[i] = it.ProdukID
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	produkResp, err := config.ProdukGRPCClient.GetProdukByIDList(ctx, &produkproto.ProdukRequestByIDList{ProdukId: produkIDs})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal ambil data produk!", err.Error())
		return
	}

	redisItems := make([]CheckoutRedisItem, 0, len(items))
	for _, item := range items {
		p, ok := produkResp.Produk[item.ProdukID]
		if !ok {
			continue
		}
		harga := p.Harga
		subtotal := harga * float64(item.Quantity)
		ri := CheckoutRedisItem{
			ProdukID:        item.ProdukID,
			NamaProduk:      p.Nama,
			KodeSKU:         p.KodeSku,
			Kemasan:         p.Kemasan,
			Satuan:          p.Satuan,
			JumlahIsi:       p.JumlahIsi,
			Kategori:        p.Kategori,
			FotoProduk:      p.FotoProduk,
			GudangID:        item.GudangID,
			NamaGudang:      item.NamaGudang,
			Quantity:        item.Quantity,
			Harga:           harga,
			Subtotal:        subtotal,
			KeranjangID:     item.KeranjangID,
			KeranjangItemID: item.KeranjangItemID,
		}
		redisItems = append(redisItems, ri)
	}

	data, err := json.Marshal(redisItems)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal encode data!", err.Error())
		return
	}
	key := "checkout:" + uid
	if err := config.RedisClient.Set(config.RedisCtx, key, data, time.Hour).Err(); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal simpan checkout!", err.Error())
		return
	}

	enc, _ := utils.EncryptAESJSON(gin.H{"items": redisItems})
	response.Success(c, http.StatusOK, "Checkout berhasil disimpan!", enc)
}

func (h *CheckoutHandler) GetCheckout(c *gin.Context) {
	userID, _ := c.Get("userID")
	uid := userID.(string)

	key := "checkout:" + uid
	val, err := config.RedisClient.Get(config.RedisCtx, key).Result()
	if err != nil {
		response.Error(c, http.StatusNotFound, "Checkout tidak ditemukan!", err.Error())
		return
	}

	var items []CheckoutRedisItem
	if err := json.Unmarshal([]byte(val), &items); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal decode checkout!", err.Error())
		return
	}

	// Group by gudang
	type GudangGroup struct {
		GudangID   string            `json:"gudang_id"`
		NamaGudang string            `json:"nama_gudang"`
		Items      []CheckoutRedisItem `json:"items"`
	}
	grouped := make(map[string]*GudangGroup)
	var grandTotal float64
	for _, item := range items {
		if _, ok := grouped[item.GudangID]; !ok {
			grouped[item.GudangID] = &GudangGroup{
				GudangID:   item.GudangID,
				NamaGudang: item.NamaGudang,
			}
		}
		grouped[item.GudangID].Items = append(grouped[item.GudangID].Items, item)
		grandTotal += item.Subtotal
	}

	result := make([]*GudangGroup, 0, len(grouped))
	for _, g := range grouped {
		result = append(result, g)
	}

	enc, _ := utils.EncryptAESJSON(gin.H{"checkout": result, "grand_total": grandTotal})
	response.Success(c, http.StatusOK, "Checkout ditemukan!", enc)
}

func (h *CheckoutHandler) ClearCheckout(c *gin.Context) {
	userID, _ := c.Get("userID")
	uid := userID.(string)
	config.RedisClient.Del(config.RedisCtx, "checkout:"+uid)
	response.Success(c, http.StatusOK, "Checkout dihapus!", nil)
}
