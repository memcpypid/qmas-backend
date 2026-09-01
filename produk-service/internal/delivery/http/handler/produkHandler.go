package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	gudangproto "produk-service/gudang-service/proto"
	"produk-service/internal/config"
	"produk-service/internal/dto"
	"produk-service/internal/service"
	"produk-service/internal/storage"
	"produk-service/pkg/response"
	stokproto "produk-service/stok-service/proto"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type ProdukHandler struct {
	svc     service.ProdukService
	logger  *zap.Logger
	storage *storage.Client
}

func NewProdukHandler(svc service.ProdukService, logger *zap.Logger, media *storage.Client) *ProdukHandler {
	return &ProdukHandler{svc: svc, logger: logger, storage: media}
}

func (h *ProdukHandler) rollbackUploads(c *gin.Context, urls []string) {
	for _, url := range urls {
		_ = h.storage.DeleteURL(c.Request.Context(), url)
	}
}

func (h *ProdukHandler) GetAllProduk(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	list, total, err := h.svc.GetAll(limit, offset, c.Query("start_date"), c.Query("end_date"))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	response.SuccessPagination(c, http.StatusOK, "Berhasil!", dto.FromProdukList(list), limit, offset, int(total))
}

func (h *ProdukHandler) GetProdukByID(c *gin.Context) {
	p, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Produk tidak ditemukan!", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromProduk(p))
}

func (h *ProdukHandler) CreateProduk(c *gin.Context) {
	nama := c.PostForm("nama")
	kemasan := c.PostForm("kemasan")
	jumlahIsi, _ := strconv.Atoi(c.PostForm("jumlah_isi"))
	satuan := c.PostForm("satuan")
	kodeSKU := c.PostForm("kode_sku")
	deskripsi := c.PostForm("deskripsi")
	kategori := c.PostForm("kategori")
	harga, _ := strconv.ParseFloat(c.PostForm("harga"), 64)

	var fotoInputs []service.FotoInput
	var uploaded []string
	form, _ := c.MultipartForm()
	if form != nil {
		if len(form.File["foto_produk[]"]) > 5 {
			response.Error(c, http.StatusBadRequest, "Maksimal 5 foto produk", "")
			return
		}
		for i, file := range form.File["foto_produk[]"] {
			url, err := h.storage.Upload(c.Request.Context(), "produk", file)
			if err != nil {
				h.rollbackUploads(c, uploaded)
				response.Error(c, http.StatusInternalServerError, "Gagal mengunggah foto", err.Error())
				return
			}
			uploaded = append(uploaded, url)
			fotoInputs = append(fotoInputs, service.FotoInput{URL: url, IsUtama: i == 0})
		}
	}

	p, err := h.svc.Create(service.CreateProdukInput{
		Nama: nama, Kemasan: kemasan, JumlahIsi: jumlahIsi, Satuan: satuan,
		KodeSKU: kodeSKU, Deskripsi: deskripsi, Kategori: kategori, Harga: harga,
		FotoURLs: fotoInputs,
	})
	if err != nil {
		h.rollbackUploads(c, uploaded)
		response.Error(c, http.StatusInternalServerError, "Gagal menyimpan produk", err.Error())
		return
	}
	response.Success(c, http.StatusCreated, "Berhasil!", dto.FromProduk(p))
}

func (h *ProdukHandler) UpdateProduk(c *gin.Context) {
	nama := c.PostForm("nama")
	kemasan := c.PostForm("kemasan")
	jumlahIsiStr := c.PostForm("jumlah_isi")
	jumlahIsi, _ := strconv.Atoi(jumlahIsiStr)
	satuan := c.PostForm("satuan")
	kodeSKU := c.PostForm("kode_sku")
	deskripsi := c.PostForm("deskripsi")
	kategori := c.PostForm("kategori")
	harga, _ := strconv.ParseFloat(c.PostForm("harga"), 64)

	var fotoInputs []service.FotoInput
	var uploaded []string
	form, _ := c.MultipartForm()
	if form != nil {
		if len(form.File["foto_produk[]"]) > 5 {
			response.Error(c, http.StatusBadRequest, "Maksimal 5 foto produk", "")
			return
		}
		for _, file := range form.File["foto_produk[]"] {
			url, err := h.storage.Upload(c.Request.Context(), "produk", file)
			if err != nil {
				h.rollbackUploads(c, uploaded)
				response.Error(c, http.StatusInternalServerError, "Gagal mengunggah foto", err.Error())
				return
			}
			uploaded = append(uploaded, url)
			fotoInputs = append(fotoInputs, service.FotoInput{URL: url})
		}
	}

	p, err := h.svc.Update(c.Param("id"), service.UpdateProdukInput{
		Nama: nama, Kemasan: kemasan, JumlahIsi: jumlahIsi, Satuan: satuan,
		KodeSKU: kodeSKU, Deskripsi: deskripsi, Kategori: kategori, Harga: harga,
		FotoURLs: fotoInputs,
	})
	if err != nil {
		h.rollbackUploads(c, uploaded)
		response.Error(c, http.StatusInternalServerError, "Gagal update", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromProduk(p))
}

func (h *ProdukHandler) DeleteProduk(c *gin.Context) {
	produk, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Produk tidak ditemukan", err.Error())
		return
	}
	if err := h.svc.Delete(c.Param("id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus", err.Error())
		return
	}
	for _, foto := range produk.FotoProduk {
		_ = h.storage.DeleteURL(c.Request.Context(), foto.URL)
	}
	response.Success(c, http.StatusOK, "Berhasil menghapus!", nil)
}

func (h *ProdukHandler) DeleteFotoProduk(c *gin.Context) {
	foto, err := h.svc.GetFoto(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusNotFound, "Foto tidak ditemukan", err.Error())
		return
	}
	if err := h.svc.DeleteFoto(c.Param("id")); err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal menghapus foto", err.Error())
		return
	}
	_ = h.storage.DeleteURL(c.Request.Context(), foto.URL)
	response.Success(c, http.StatusOK, "Berhasil menghapus foto!", nil)
}

func (h *ProdukHandler) GetProdukPenjualan(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	tanggal := time.Now().Format("2006-01-02")

	type stokItem struct {
		ProdukID      string `json:"produk_id"`
		GudangID      string `json:"gudang_id"`
		StokAkhirBaik int32  `json:"stok_akhir_baik"`
		JmlPenjualan  int32  `json:"jml_penjualan"`
	}
	type gudangItem struct {
		ID   string `json:"id"`
		Nama string `json:"nama"`
	}

	var stokList []stokItem
	var gudangList []gudangItem

	if config.CommProtocol == "http" {
		if config.HTTPStokURL != "" {
			httpCli := &http.Client{Timeout: 5 * time.Second}
			if resp, err := httpCli.Get(fmt.Sprintf("%s/internal/stok/penjualan?tanggal=%s", config.HTTPStokURL, tanggal)); err == nil {
				defer resp.Body.Close()
				var result struct {
					Data struct {
						StokPenjualan []stokItem `json:"stok_penjualan"`
					} `json:"data"`
				}
				json.NewDecoder(resp.Body).Decode(&result)
				stokList = result.Data.StokPenjualan
			}
		}
		if config.HTTPGudangURL != "" {
			httpCli := &http.Client{Timeout: 5 * time.Second}
			if resp, err := httpCli.Get(fmt.Sprintf("%s/internal/gudang/all", config.HTTPGudangURL)); err == nil {
				defer resp.Body.Close()
				var result struct {
					Data struct {
						Gudangs []gudangItem `json:"gudangs"`
					} `json:"data"`
				}
				json.NewDecoder(resp.Body).Decode(&result)
				gudangList = result.Data.Gudangs
			}
		}
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if config.StokGRPCClient != nil {
			if stokResp, err := config.StokGRPCClient.GetStokPenjualan(ctx, &stokproto.StokPenjualanRequest{Tanggal: tanggal}); err == nil {
				for _, s := range stokResp.StokPenjualan {
					stokList = append(stokList, stokItem{ProdukID: s.ProdukId, GudangID: s.GudangId, StokAkhirBaik: s.StokAkhirBaik, JmlPenjualan: s.JmlPenjualan})
				}
			}
		}
		if config.GudangGRPCClient != nil {
			if gudangResp, err := config.GudangGRPCClient.GetAllGudang(context.Background(), &gudangproto.Empty{}); err == nil {
				for _, g := range gudangResp.Gudangs {
					gudangList = append(gudangList, gudangItem{ID: g.Id, Nama: g.Nama})
				}
			}
		}
	}

	produkList, _, err := h.svc.GetAll(100, 0, "", "")
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data produk", err.Error())
		return
	}
	type ProdukGudangStok struct {
		ID            string                   `json:"id"`
		Nama          string                   `json:"nama"`
		GudangID      string                   `json:"gudang_id"`
		NamaGudang    string                   `json:"nama_gudang"`
		StokAkhirBaik int32                    `json:"stok_akhir_baik"`
		JmlPenjualan  int32                    `json:"jml_penjualan"`
		Harga         float64                  `json:"harga"`
		FotoProduk    []dto.ProdukFotoResponse `json:"foto_produk"`
	}
	var hasil []ProdukGudangStok
	for _, p := range produkList {
		for _, g := range gudangList {
			item := ProdukGudangStok{ID: p.ID.String(), Nama: p.Nama, GudangID: g.ID, NamaGudang: g.Nama, Harga: p.Harga, FotoProduk: dto.FromProdukFotoList(p.FotoProduk)}
			for _, stok := range stokList {
				if stok.ProdukID == p.ID.String() && stok.GudangID == g.ID {
					item.StokAkhirBaik = stok.StokAkhirBaik
					item.JmlPenjualan = stok.JmlPenjualan
					break
				}
			}
			hasil = append(hasil, item)
		}
	}
	total := len(hasil)
	offset := (page - 1) * limit
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	response.SuccessPagination(c, http.StatusOK, "Berhasil!", hasil[offset:end], limit, offset, total)
}

func (h *ProdukHandler) GetAllFotoProduk(c *gin.Context) {
	list, err := h.svc.GetAllFoto()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data foto", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", dto.FromProdukFotoList(list))
}

func (h *ProdukHandler) GetAllKemasanProduk(c *gin.Context) {
	list, err := h.svc.GetAllKemasanProduk()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil kemasan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", list)
}

func (h *ProdukHandler) GetAllSatuanProduk(c *gin.Context) {
	list, err := h.svc.GetAllSatuanProduk()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil satuan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", list)
}

func (h *ProdukHandler) GetAllKategoriProduk(c *gin.Context) {
	list, err := h.svc.GetAllKategoriProduk()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil kategori", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", list)
}

func (h *ProdukHandler) GetFilterKemasan(c *gin.Context) {
	list, err := h.svc.GetKemasanWithCount()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil filter kemasan", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", list)
}

func (h *ProdukHandler) GetFilterKategori(c *gin.Context) {
	list, err := h.svc.GetKategoriWithCount()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil filter kategori", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", list)
}

func (h *ProdukHandler) GetFilterProvinsi(c *gin.Context) {
	list, err := h.svc.GetFilterProvinsi()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data provinsi", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", list)
}

func (h *ProdukHandler) GetFilterKota(c *gin.Context) {
	wilayahID := c.Query("wilayah_id")
	list, err := h.svc.GetFilterKota(wilayahID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data kota", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", list)
}

func (h *ProdukHandler) GetFilterGudang(c *gin.Context) {
	userID := c.GetString("UserID")
	list, err := h.svc.GetFilterGudangByUser(userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Gagal mengambil data gudang", err.Error())
		return
	}
	response.Success(c, http.StatusOK, "Berhasil!", list)
}

func (h *ProdukHandler) GetDetailProdukGudangPenjualan(c *gin.Context) {
	produkID := c.Query("produk_id")
	gudangID := c.Query("gudang_id")
	if produkID == "" || gudangID == "" {
		response.Error(c, http.StatusBadRequest, "produk_id dan gudang_id wajib diisi", "")
		return
	}

	p, err := h.svc.GetByID(produkID)
	if err != nil {
		response.Error(c, http.StatusNotFound, "Produk tidak ditemukan", err.Error())
		return
	}

	tanggal := time.Now().Format("2006-01-02")

	var stokData interface{}
	var gudangData interface{}

	if config.CommProtocol == "http" {
		httpCli := &http.Client{Timeout: 5 * time.Second}
		if config.HTTPStokURL != "" {
			url := fmt.Sprintf("%s/internal/stok/masuk-harian?gudang_id=%s&produk_id=%s&tanggal=%s", config.HTTPStokURL, gudangID, produkID, tanggal)
			if resp, err := httpCli.Get(url); err == nil {
				defer resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					var result struct {
						Data struct {
							StokAkhirBaik  int32 `json:"stok_akhir_baik"`
							TotalStokAkhir int32 `json:"total_stok_akhir"`
						} `json:"data"`
					}
					if json.NewDecoder(resp.Body).Decode(&result) == nil {
						stokData = gin.H{"stok_akhir_baik": result.Data.StokAkhirBaik, "total_stok_akhir": result.Data.TotalStokAkhir}
					}
				} else {
					io.Copy(io.Discard, resp.Body)
				}
			}
		}
		if config.HTTPGudangURL != "" {
			url := fmt.Sprintf("%s/internal/gudang/by-id/%s", config.HTTPGudangURL, gudangID)
			if resp, err := httpCli.Get(url); err == nil {
				defer resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					var result struct {
						Data struct {
							ID     string `json:"id"`
							Nama   string `json:"nama"`
							Alamat string `json:"alamat"`
							Aktif  bool   `json:"aktif"`
						} `json:"data"`
					}
					if json.NewDecoder(resp.Body).Decode(&result) == nil {
						gudangData = gin.H{"id": result.Data.ID, "nama": result.Data.Nama, "alamat": result.Data.Alamat, "aktif": result.Data.Aktif}
					}
				} else {
					io.Copy(io.Discard, resp.Body)
				}
			}
		}
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if config.StokGRPCClient != nil {
			if stokResp, err := config.StokGRPCClient.GetStokMasukHarian(ctx, &stokproto.StokQueryRequest{GudangId: gudangID, ProdukId: produkID, Tanggal: tanggal}); err == nil {
				stokData = gin.H{"stok_akhir_baik": stokResp.GetStokAkhirBaik(), "total_stok_akhir": stokResp.GetTotalStokAkhir()}
			}
		}
		if config.GudangGRPCClient != nil {
			if gudangResp, err := config.GudangGRPCClient.GetGudangByID(context.Background(), &gudangproto.GudangRequestByID{GudangId: gudangID}); err == nil {
				gudangData = gin.H{"id": gudangResp.GetId(), "nama": gudangResp.GetNama(), "alamat": gudangResp.GetAlamat(), "aktif": gudangResp.GetAktif()}
			}
		}
	}

	response.Success(c, http.StatusOK, "Berhasil!", gin.H{
		"produk": dto.FromProduk(p),
		"gudang": gudangData,
		"stok":   stokData,
	})
}

// InternalGetProdukByID - called by other services via HTTP REST
func (h *ProdukHandler) InternalGetProdukByID(c *gin.Context) {
	p, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
		return
	}
	var fotoURLs []string
	for _, f := range p.FotoProduk {
		fotoURLs = append(fotoURLs, f.URL)
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"id": p.ID.String(), "nama": p.Nama, "kode_sku": p.KodeSKU,
		"kemasan": p.Kemasan, "jumlah_isi": p.JumlahIsi, "satuan": p.Satuan,
		"deskripsi": p.Deskripsi, "kategori": p.Kategori, "harga": p.Harga,
		"foto_produk": fotoURLs,
	}})
}

// InternalGetProdukByIDList - called by other services via HTTP REST
func (h *ProdukHandler) InternalGetProdukByIDList(c *gin.Context) {
	var req struct {
		IDs []string `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	list, err := h.svc.GetByIDList(req.IDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil produk"})
		return
	}
	result := make(map[string]gin.H, len(list))
	for _, p := range list {
		var fotoURLs []string
		for _, f := range p.FotoProduk {
			fotoURLs = append(fotoURLs, f.URL)
		}
		result[p.ID.String()] = gin.H{
			"id": p.ID.String(), "nama": p.Nama, "kode_sku": p.KodeSKU,
			"kemasan": p.Kemasan, "jumlah_isi": p.JumlahIsi, "satuan": p.Satuan,
			"deskripsi": p.Deskripsi, "kategori": p.Kategori, "harga": p.Harga,
			"foto_produk": fotoURLs,
		}
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}
