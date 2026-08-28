package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"order-service/internal/config"
	"order-service/pkg/response"
	"time"

	gudangproto "order-service/gudang-service/proto"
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
	ProdukID        string   `json:"produk_id"`
	NamaProduk      string   `json:"nama_produk"`
	KodeSKU         string   `json:"kode_sku"`
	Kemasan         string   `json:"kemasan"`
	Satuan          string   `json:"satuan"`
	JumlahIsi       int32    `json:"jumlah_isi"`
	Kategori        string   `json:"kategori"`
	FotoProduk      []string `json:"foto_produk"`
	GudangID        string   `json:"gudang_id"`
	NamaGudang      string   `json:"nama_gudang"`
	Quantity        int      `json:"quantity"`
	Harga           float64  `json:"harga"`
	Subtotal        float64  `json:"subtotal"`
	KeranjangID     *string  `json:"keranjang_id,omitempty"`
	KeranjangItemID *string  `json:"keranjang_item_id,omitempty"`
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
	if len(items) == 0 {
		response.Error(c, http.StatusBadRequest, "Checkout harus memiliki item", "")
		return
	}

	produkIDs := make([]string, len(items))
	for i, it := range items {
		if it.Quantity <= 0 || it.ProdukID == "" || it.GudangID == "" {
			response.Error(c, http.StatusBadRequest, "Item checkout tidak valid", "produk_id, gudang_id, dan quantity wajib valid")
			return
		}
		produkIDs[i] = it.ProdukID
	}

	type localProduk struct {
		Nama, KodeSku, Kemasan, Satuan, Kategori string
		JumlahIsi                                int32
		Harga                                    float64
		FotoProduk                               []string
	}
	produkMap := map[string]*localProduk{}

	if config.CommProtocol == "http" {
		if config.ProdukHTTP == nil {
			response.Error(c, http.StatusServiceUnavailable, "Produk service tidak tersedia", "HTTP produk client belum terinisialisasi")
			return
		} else {
			if m, err := config.ProdukHTTP.GetProdukByIDList(produkIDs); err == nil {
				for id, p := range m {
					produkMap[id] = &localProduk{Nama: p.Nama, KodeSku: p.KodeSku, Kemasan: p.Kemasan, Satuan: p.Satuan, Kategori: p.Kategori, JumlahIsi: p.JumlahIsi, Harga: float64(p.Harga)}
				}
			}
		}
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if config.ProdukGRPCClient == nil {
			response.Error(c, http.StatusServiceUnavailable, "Produk service tidak tersedia", "gRPC produk client belum terinisialisasi")
			return
		} else {
			if produkResp, err := config.ProdukGRPCClient.GetProdukByIDList(ctx, &produkproto.ProdukRequestByIDList{ProdukId: produkIDs}); err == nil {
				for id, p := range produkResp.Produk {
					produkMap[id] = &localProduk{Nama: p.Nama, KodeSku: p.KodeSku, Kemasan: p.Kemasan, Satuan: p.Satuan, Kategori: p.Kategori, JumlahIsi: p.JumlahIsi, Harga: p.Harga, FotoProduk: p.FotoProduk}
				}
			}
		}
	}
	if len(produkMap) == 0 {
		response.Error(c, http.StatusInternalServerError, "Gagal ambil data produk!", "tidak ada data produk")
		return
	}

	redisItems := make([]CheckoutRedisItem, 0, len(items))
	for _, item := range items {
		p, ok := produkMap[item.ProdukID]
		if !ok {
			response.Error(c, http.StatusConflict, "Produk tidak lagi tersedia", item.ProdukID)
			return
		}
		subtotal := p.Harga * float64(item.Quantity)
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
			Harga:           p.Harga,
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

	response.Success(c, http.StatusOK, "Checkout berhasil disimpan!", gin.H{"items": redisItems})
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
	type Gudang struct {
		Nama   string `json:"nama"`
		Alamat string `json:"alamat"`
	}
	type GudangGroup struct {
		GudangID   string              `json:"gudang_id"`
		NamaGudang string              `json:"nama_gudang"`
		Gudang     Gudang              `json:"gudang"`
		Items      []CheckoutRedisItem `json:"items"`
	}
	grouped := make(map[string]*GudangGroup)
	var grandTotal float64
	for _, item := range items {
		if _, ok := grouped[item.GudangID]; !ok {
			grouped[item.GudangID] = &GudangGroup{
				GudangID:   item.GudangID,
				NamaGudang: item.NamaGudang,
				Gudang:     Gudang{Nama: item.NamaGudang},
			}
		}
		grouped[item.GudangID].Items = append(grouped[item.GudangID].Items, item)
		grandTotal += item.Subtotal
	}

	result := make([]*GudangGroup, 0, len(grouped))
	if config.CommProtocol == "http" {
		for _, g := range grouped {
			if config.GudangHTTP != nil {
				if gudangResp, err := config.GudangHTTP.GetGudangByID(g.GudangID); err == nil {
					g.Gudang.Alamat = gudangResp.Alamat
				}
			}
			result = append(result, g)
		}
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, g := range grouped {
			if config.GudangGRPCClient != nil {
				if gudangResp, err := config.GudangGRPCClient.GetGudangByID(ctx, &gudangproto.GudangRequestByID{GudangId: g.GudangID}); err == nil {
					g.Gudang.Alamat = gudangResp.Alamat
				}
			}
			result = append(result, g)
		}
	}

	response.Success(c, http.StatusOK, "Checkout ditemukan!", gin.H{"checkout": result, "grand_total": grandTotal})
}

func (h *CheckoutHandler) ClearCheckout(c *gin.Context) {
	userID, _ := c.Get("userID")
	uid := userID.(string)
	config.RedisClient.Del(config.RedisCtx, "checkout:"+uid)
	response.Success(c, http.StatusOK, "Checkout dihapus!", nil)
}
