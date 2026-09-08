package handler

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	httpclient "order-service/internal/client/http"
	"order-service/internal/config"
	"order-service/internal/dto"
	"order-service/internal/entity"
	"order-service/internal/service"
	"order-service/internal/storage"
	"order-service/pkg/response"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	authproto "order-service/auth-service/proto"
	gudangproto "order-service/gudang-service/proto"
	produkproto "order-service/produk-service/proto"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type OrderHandler struct {
	svc     service.OrderService
	logger  *zap.Logger
	storage *storage.Client
}

func NewOrderHandler(svc service.OrderService, logger *zap.Logger, media *storage.Client) *OrderHandler {
	return &OrderHandler{svc: svc, logger: logger, storage: media}
}

func (h *OrderHandler) GetAllOrder(c *gin.Context) {
	userID := c.Query("user_id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	list, total, err := h.svc.GetAll(userID, limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	response.SuccessPagination(c, http.StatusOK, "Berhasil!", h.enrichOrders(list), limit, offset, int(total))
}

// enrichOrders melengkapi setiap order dengan info customer, alamat, produk,
// dan gudang — order-service sendiri hanya menyimpan ID mentah, jadi data
// nama/detail diambil dari service lain (produk/gudang/auth, semua switchable
// HTTP atau gRPC lewat config.CommProtocol).
func (h *OrderHandler) enrichOrders(list []entity.Order) []gin.H {
	produkIDSet := map[string]bool{}
	gudangIDSet := map[string]bool{}
	dataUserIDSet := map[string]bool{}
	alamatIDSet := map[string]bool{}
	for _, o := range list {
		dataUserIDSet[o.DataUserID.String()] = true
		alamatIDSet[o.AlamatID.String()] = true
		for _, it := range o.OrderItems {
			produkIDSet[it.ProdukID.String()] = true
			gudangIDSet[it.GudangID.String()] = true
		}
	}

	produkIDs := make([]string, 0, len(produkIDSet))
	for id := range produkIDSet {
		produkIDs = append(produkIDs, id)
	}
	dataUserIDs := make([]string, 0, len(dataUserIDSet))
	for id := range dataUserIDSet {
		dataUserIDs = append(dataUserIDs, id)
	}

	type produkData struct {
		Nama, KodeSku, Kemasan, Satuan, Kategori string
		JumlahIsi                                int32
	}
	type gudangData struct{ Nama string }

	normProduk := map[string]*produkData{}
	normGudang := map[string]*gudangData{}

	if config.CommProtocol == "http" {
		if config.ProdukHTTP != nil {
			if m, err := config.ProdukHTTP.GetProdukByIDList(produkIDs); err == nil {
				for id, p := range m {
					normProduk[id] = &produkData{Nama: p.Nama, KodeSku: p.KodeSku, Kemasan: p.Kemasan, Satuan: p.Satuan, Kategori: p.Kategori, JumlahIsi: p.JumlahIsi}
				}
			}
		}
		if config.GudangHTTP != nil {
			for id := range gudangIDSet {
				if g, err := config.GudangHTTP.GetGudangByID(id); err == nil {
					normGudang[id] = &gudangData{Nama: g.Nama}
				}
			}
		}
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if config.ProdukGRPCClient != nil {
			if produkResp, err := config.ProdukGRPCClient.GetProdukByIDList(ctx, &produkproto.ProdukRequestByIDList{ProdukId: produkIDs}); err == nil {
				for id, p := range produkResp.Produk {
					normProduk[id] = &produkData{Nama: p.Nama, KodeSku: p.KodeSku, Kemasan: p.Kemasan, Satuan: p.Satuan, Kategori: p.Kategori, JumlahIsi: p.JumlahIsi}
				}
			}
		}
		if config.GudangGRPCClient != nil {
			for id := range gudangIDSet {
				if g, err := config.GudangGRPCClient.GetGudangByID(ctx, &gudangproto.GudangRequestByID{GudangId: id}); err == nil {
					normGudang[id] = &gudangData{Nama: g.Nama}
				}
			}
		}
	}

	userMap := map[string]*httpclient.EcommerceUserInfo{}
	if config.CommProtocol == "http" {
		if config.AuthEcommerceHTTP != nil {
			if m, err := config.AuthEcommerceHTTP.GetUsersByDataUserIDs(dataUserIDs); err == nil {
				userMap = m
			}
		}
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if config.AuthGRPCClient != nil {
			if resp, err := config.AuthGRPCClient.EcommerceUserDataList(ctx, &authproto.EcommerceUserDataRequestList{DataUserID: dataUserIDs}); err == nil {
				for id, u := range resp.Users {
					userMap[id] = &httpclient.EcommerceUserInfo{NamaDepan: u.NamaDepan, NamaBelakang: u.NamaBelakang, NoWA: u.NoWA, Email: u.Email}
				}
			}
		}
	}

	alamatMap := map[string]*entity.AlamatUser{}
	for id := range alamatIDSet {
		if a, err := h.svc.GetAlamat(id); err == nil {
			alamatMap[id] = a
		}
	}

	out := make([]gin.H, 0, len(list))
	for _, o := range list {
		items := make([]gin.H, 0, len(o.OrderItems))
		for _, it := range o.OrderItems {
			p := normProduk[it.ProdukID.String()]
			g := normGudang[it.GudangID.String()]
			// Historical orders remain readable after a product is archived or the
			// product service is temporarily unavailable.
			produkInfo := gin.H{"nama": it.NamaProduk, "kode_sku": it.KodeSKU}
			if p != nil {
				produkInfo = gin.H{
					"nama": p.Nama, "kode_sku": p.KodeSku, "kemasan": p.Kemasan,
					"satuan": p.Satuan, "kategori": p.Kategori, "jumlah_isi": p.JumlahIsi,
				}
			}
			gudangInfo := gin.H{}
			if g != nil {
				gudangInfo = gin.H{"nama": g.Nama}
			}
			items = append(items, gin.H{
				"id": it.ID, "produk_id": it.ProdukID, "gudang_id": it.GudangID,
				"jumlah": it.Jumlah, "harga": it.Harga,
				"produk": produkInfo, "gudang": gudangInfo,
			})
		}

		customer := gin.H{}
		if u := userMap[o.DataUserID.String()]; u != nil {
			customer = gin.H{
				"nama_depan": u.NamaDepan, "nama_belakang": u.NamaBelakang,
				"no_wa": u.NoWA, "email": u.Email,
			}
		}

		alamat := gin.H{}
		if a := alamatMap[o.AlamatID.String()]; a != nil {
			alamat = gin.H{"label": a.Label, "detail": a.Detail}
		}

		out = append(out, gin.H{
			"id": o.ID, "nomor_faktur": o.NomorFaktur, "status": o.Status,
			"total_harga": o.TotalHarga, "created_at": o.CreatedAt, "updated_at": o.UpdatedAt,
			"customer": customer, "alamat": alamat, "items": items, "order_items": items,
			"pembayaran": dto.FromPembayaran(&o.Pembayaran),
		})
	}
	return out
}

func (h *OrderHandler) GetOrderByID(c *gin.Context) {
	o, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Order tidak ditemukan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", h.enrichOrders([]entity.Order{*o})[0])
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	userID, _ := c.Get("userID")

	var req struct {
		DataUserID string `json:"data_user_id" binding:"required"`
		AlamatID   string `json:"alamat_id" binding:"required"`
		Items      []struct {
			ProdukID string `json:"produk_id" binding:"required"`
			GudangID string `json:"gudang_id" binding:"required"`
			Jumlah   int    `json:"jumlah" binding:"required"`
		} `json:"items" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}

	dataUserID, err := uuid.Parse(req.DataUserID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "data_user_id tidak valid", err.Error())
		return
	}
	alamatID, err := uuid.Parse(req.AlamatID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "alamat_id tidak valid", err.Error())
		return
	}
	idempotencyKey := c.GetHeader("Idempotency-Key")
	if idempotencyKey == "" {
		idempotencyKey = uuid.NewString()
	}
	digest := sha256.Sum256([]byte(userID.(string) + ":" + idempotencyKey))
	nomorFaktur := fmt.Sprintf("INV-%x", digest[:16])

	var items []service.OrderItemInput
	for _, it := range req.Items {
		produkID, err := uuid.Parse(it.ProdukID)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "produk_id tidak valid", err.Error())
			return
		}
		gudangID, err := uuid.Parse(it.GudangID)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "gudang_id tidak valid", err.Error())
			return
		}
		if it.Jumlah <= 0 {
			response.Error(c, http.StatusBadRequest, "jumlah item harus lebih dari 0", "")
			return
		}
		items = append(items, service.OrderItemInput{
			ProdukID: produkID,
			GudangID: gudangID,
			Jumlah:   it.Jumlah,
		})
	}

	order, err := h.svc.CreateOrder(service.CreateOrderInput{
		DataUserID:  dataUserID,
		AlamatID:    alamatID,
		NomorFaktur: nomorFaktur,
		Items:       items,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat order", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Order berhasil dibuat!", dto.FromOrder(order))
}

func (h *OrderHandler) UpdateStatusOrder(c *gin.Context) {
	userID, _ := c.Get("userID")
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	if err := h.svc.UpdateStatusByUser(c.Param("id"), req.Status, userID.(string)); err != nil {
		response.Error(c, http.StatusForbidden, "Gagal update status", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Status berhasil diupdate!", nil)
}

func (h *OrderHandler) DeleteOrder(c *gin.Context) {
	if err := h.svc.Delete(c.Param("id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus order", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Order berhasil dihapus!", nil)
}

func (h *OrderHandler) GetOrdersByUser(c *gin.Context) {
	userID, _ := c.Get("userID")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	list, total, err := h.svc.GetOrdersByUser(userID.(string), limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data order", err.Error())
		return
	}
	response.SuccessPagination(c, http.StatusOK, "Berhasil!", h.enrichOrders(list), limit, offset, int(total))
}

func (h *OrderHandler) GetOrdersByGudangAdmin(c *gin.Context) {
	userID, _ := c.Get("userID")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	list, total, err := h.svc.GetOrdersByGudangAdmin(userID.(string), limit, offset)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data order", err.Error())
		return
	}
	response.SuccessPagination(c, http.StatusOK, "Berhasil!", h.enrichOrders(list), limit, offset, int(total))
}

func (h *OrderHandler) CountOrdersByUser(c *gin.Context) {
	userID, _ := c.Get("userID")
	count, err := h.svc.CountOrdersByUser(userID.(string))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghitung order", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", gin.H{"count": count})
}

func (h *OrderHandler) UpdateStatusOrderAdmin(c *gin.Context) {
	isAdmin, _ := c.Get("IsAdmin")
	if isAdmin != true {
		response.Error(c, http.StatusForbidden, "Tidak memiliki izin", "")
		return
	}
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	if err := h.svc.UpdateStatus(c.Param("id"), req.Status); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update status", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Status berhasil diupdate!", nil)
}

func (h *OrderHandler) UpdateHargaItems(c *gin.Context) {
	var req struct {
		Items []struct {
			ItemID string  `json:"item_id" binding:"required"`
			Harga  float64 `json:"harga" binding:"required"`
		} `json:"items" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	var inputs []service.UpdateHargaItemInput
	for _, it := range req.Items {
		inputs = append(inputs, service.UpdateHargaItemInput{ItemID: it.ItemID, Harga: it.Harga})
	}
	if err := h.svc.UpdateHargaItems(c.Param("id"), inputs); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update harga item", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Harga item berhasil diupdate!", nil)
}

// suppress unused import warnings
var _ = fmt.Sprintf
var _ = time.Now

func (h *OrderHandler) GetAlamatByUser(c *gin.Context) {
	list, err := h.svc.GetAlamatByUser(c.Param("user_id"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil alamat", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromAlamatUserList(list))
}

func (h *OrderHandler) CreateAlamat(c *gin.Context) {
	var req struct {
		UserDataID string   `json:"user_data_id" binding:"required"`
		Label      string   `json:"label" binding:"required"`
		Detail     string   `json:"detail" binding:"required"`
		IsDefault  bool     `json:"is_default"`
		DaerahID   string   `json:"daerah_id" binding:"required"`
		WilayahID  string   `json:"wilayah_id" binding:"required"`
		Latitude   *float64 `json:"latitude"`
		Longitude  *float64 `json:"longitude"`
		FotoAlamat *string  `json:"foto_alamat"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	userDataID, _ := uuid.Parse(req.UserDataID)
	daerahID, _ := uuid.Parse(req.DaerahID)
	wilayahID, _ := uuid.Parse(req.WilayahID)

	a, err := h.svc.CreateAlamat(service.CreateAlamatInput{
		UserDataID: userDataID,
		Label:      req.Label,
		Detail:     req.Detail,
		IsDefault:  req.IsDefault,
		DaerahID:   daerahID,
		WilayahID:  wilayahID,
		Latitude:   req.Latitude,
		Longitude:  req.Longitude,
		FotoAlamat: req.FotoAlamat,
	})
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal membuat alamat", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Alamat berhasil ditambahkan!", dto.FromAlamatUser(a))
}

func (h *OrderHandler) saveFotoAlamat(c *gin.Context) (*string, error) {
	file, err := c.FormFile("foto_alamat")
	if err != nil {
		return nil, err
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
		return nil, fmt.Errorf("format foto harus jpg, jpeg, png, atau webp")
	}
	if file.Size > 5<<20 {
		return nil, fmt.Errorf("ukuran foto maksimal 5 MB")
	}
	url, err := h.storage.Upload(c.Request.Context(), "alamat", file)
	if err != nil {
		return nil, err
	}
	return &url, nil
}

func parseOptionalFloat(value string) (*float64, error) {
	if value == "" {
		return nil, nil
	}
	v, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (h *OrderHandler) removeUpload(c *gin.Context, url *string) {
	if url != nil {
		_ = h.storage.DeleteURL(c.Request.Context(), *url)
	}
}

func (h *OrderHandler) CreateAlamatImage(c *gin.Context) {
	userDataID, err := uuid.Parse(c.PostForm("user_data_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", "user_data_id tidak valid")
		return
	}
	daerahID, err := uuid.Parse(c.PostForm("daerah_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", "daerah_id tidak valid")
		return
	}
	wilayahID, err := uuid.Parse(c.PostForm("wilayah_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", "wilayah_id tidak valid")
		return
	}
	latitude, err := parseOptionalFloat(c.PostForm("latitude"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", "latitude tidak valid")
		return
	}
	longitude, err := parseOptionalFloat(c.PostForm("longitude"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", "longitude tidak valid")
		return
	}
	foto, err := h.saveFotoAlamat(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Gagal menyimpan foto alamat", err.Error())
		return
	}
	a, err := h.svc.CreateAlamat(service.CreateAlamatInput{
		UserDataID: userDataID, Label: c.PostForm("label"), Detail: c.PostForm("detail"),
		IsDefault: c.PostForm("is_default") == "true", DaerahID: daerahID, WilayahID: wilayahID,
		Latitude: latitude, Longitude: longitude, FotoAlamat: foto,
	})
	if err != nil {
		h.removeUpload(c, foto)
		response.Error(c, http.StatusInternalServerError, "Gagal membuat alamat", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Alamat berhasil ditambahkan!", dto.FromAlamatUser(a))
}

func (h *OrderHandler) UpdateAlamatImage(c *gin.Context) {
	current, err := h.svc.GetAlamat(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Alamat tidak ditemukan", err.Error())
		return
	}
	daerahID, err := uuid.Parse(c.PostForm("daerah_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", "daerah_id tidak valid")
		return
	}
	wilayahID, err := uuid.Parse(c.PostForm("wilayah_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", "wilayah_id tidak valid")
		return
	}
	latitude, err := parseOptionalFloat(c.PostForm("latitude"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", "latitude tidak valid")
		return
	}
	longitude, err := parseOptionalFloat(c.PostForm("longitude"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", "longitude tidak valid")
		return
	}
	foto, err := h.saveFotoAlamat(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Gagal menyimpan foto alamat", err.Error())
		return
	}
	err = h.svc.UpdateAlamat(c.Param("id"), service.CreateAlamatInput{
		Label: c.PostForm("label"), Detail: c.PostForm("detail"), IsDefault: c.PostForm("is_default") == "true",
		DaerahID: daerahID, WilayahID: wilayahID, Latitude: latitude, Longitude: longitude, FotoAlamat: foto,
	})
	if err != nil {
		h.removeUpload(c, foto)
		response.Error(c, http.StatusInternalServerError, "Gagal update alamat", err.Error())
		return
	}
	h.removeUpload(c, current.FotoAlamat)
	response.Success(c, http.StatusOK, "Alamat berhasil diupdate!", nil)
}

func (h *OrderHandler) UpdateAlamat(c *gin.Context) {
	var req struct {
		Label      string   `json:"label"`
		Detail     string   `json:"detail"`
		IsDefault  bool     `json:"is_default"`
		DaerahID   string   `json:"daerah_id"`
		WilayahID  string   `json:"wilayah_id"`
		Latitude   *float64 `json:"latitude"`
		Longitude  *float64 `json:"longitude"`
		FotoAlamat *string  `json:"foto_alamat"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Data tidak valid", err.Error())
		return
	}
	daerahID, _ := uuid.Parse(req.DaerahID)
	wilayahID, _ := uuid.Parse(req.WilayahID)
	if err := h.svc.UpdateAlamat(c.Param("id"), service.CreateAlamatInput{
		Label: req.Label, Detail: req.Detail, IsDefault: req.IsDefault,
		DaerahID: daerahID, WilayahID: wilayahID,
		Latitude: req.Latitude, Longitude: req.Longitude, FotoAlamat: req.FotoAlamat,
	}); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal update alamat", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Alamat berhasil diupdate!", nil)
}

func (h *OrderHandler) DeleteAlamat(c *gin.Context) {
	if err := h.svc.DeleteAlamat(c.Param("id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus alamat", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Alamat berhasil dihapus!", nil)
}
