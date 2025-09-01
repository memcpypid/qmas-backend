package controller

import (
	"fmt"
	"net/http"
	"path/filepath"
	"produk-service/config"
	"produk-service/grpcclient"
	"produk-service/helper"
	"produk-service/model"
	"produk-service/utils"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func GetAllProduk(c *gin.Context) {
	var produk []model.Produk
	var total int64
	limitQuery := c.DefaultQuery("limit", "10")
	offsetQuery := c.DefaultQuery("offset", "0")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	limit, err := strconv.Atoi(limitQuery)
	if err != nil || limit <= 0 || limit > 100 {
		limit = 10
	}
	offset, err := strconv.Atoi(offsetQuery)
	if err != nil || offset < 0 {
		offset = 0
	}

	db := config.DB.Preload("FotoProduk").Model(&model.Produk{})
	layout := "2006-01-02"
	if startDate != "" && endDate != "" {
		if _, err := time.Parse(layout, startDate); err != nil {
			helper.Error(c, http.StatusBadRequest, "Format start_date salah (YYYY-MM-DD)", err.Error())
			return
		}
		if _, err := time.Parse(layout, endDate); err != nil {
			helper.Error(c, http.StatusBadRequest, "Format end_date salah (YYYY-MM-DD)", err.Error())
			return
		}
		db = db.Where("created_at BETWEEN ? AND ?", startDate+" 00:00:00", endDate+" 23:59:59")
	}

	if err := db.Count(&total).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal menghitung data", err.Error())
		return
	}
	if err := db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&produk).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data", err.Error())
		return
	}
	encrypted, err := utils.EncryptAESJSON(produk)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.SuccessPagination(c, http.StatusOK, "Berhasil ambil data Mutasi!", encrypted, limit, offset, int(total))
}

func GetProdukByID(c *gin.Context) {
	id := c.Param("id")
	var produk model.Produk
	if err := config.DB.Preload("FotoProduk").First(&produk, "id = ?", id).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Produk Tidak Di Temukan!", err.Error())
		return
	}
	encrypted, err := utils.EncryptAESJSON(produk)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil Mengambil Data Produk!", encrypted)
}

func CreateProduk(c *gin.Context) {
	nama := c.PostForm("nama")
	kemasan := c.PostForm("kemasan")
	jumlahIsi, _ := strconv.Atoi(c.PostForm("jumlah_isi"))
	satuan := c.PostForm("satuan")
	kodeSKU := c.PostForm("kode_sku")
	deskripsi := c.PostForm("deskripsi")
	kategori := c.PostForm("kategori")
	harga, _ := strconv.ParseFloat(c.PostForm("harga"), 64)
	if nama == "" || kodeSKU == "" || kategori == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Field wajib tidak lengkap"})
		return
	}
	produk := model.Produk{
		ID:         uuid.New(),
		Nama:       nama,
		Kemasan:    kemasan,
		JumlahIsi:  jumlahIsi,
		Satuan:     satuan,
		KodeSKU:    kodeSKU,
		Deskripsi:  deskripsi,
		Kategori:   kategori,
		Harga:      harga,
		FotoProduk: []model.ProdukFoto{},
	}
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal membaca form"})
		return
	}

	files := form.File["foto_produk[]"]
	for i, file := range files {
		filename := fmt.Sprintf("%s_%d_%s", produk.ID.String(), i, file.Filename)
		savePath := filepath.Join("uploads/produk", filename)

		if err := c.SaveUploadedFile(file, savePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan file"})
			return
		}
		produk.FotoProduk = append(produk.FotoProduk, model.ProdukFoto{
			ID:       uuid.New(),
			ProdukID: produk.ID,
			URL:      "/uploads/produk/" + filename,
			IsUtama:  i == 0,
		})
	}
	produk.Slug = produk.Nama + "-" + produk.Kemasan + "-" + produk.Kategori
	if err := config.DB.Create(&produk).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan produk"})
		return
	}
	encrypted, err := utils.EncryptAESJSON(produk)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.Success(c, http.StatusCreated, "Berhasil Menambahkan Data Produk!", encrypted)
}

func UpdateProduk(c *gin.Context) {
	id := c.Param("id")
	produkID, err := uuid.Parse(id)
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "ID tidak valid", err.Error())
		return
	}

	var produk model.Produk
	if err := config.DB.Preload("FotoProduk").First(&produk, "id = ?", produkID).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "Produk tidak ditemukan", err.Error())
		return
	}
	if nama := c.PostForm("nama"); nama != "" {
		produk.Nama = nama

	}
	if kemasan := c.PostForm("kemasan"); kemasan != "" {
		produk.Kemasan = kemasan
	}
	if jumlahIsiStr := c.PostForm("jumlah_isi"); jumlahIsiStr != "" {
		if jumlahIsi, err := strconv.Atoi(jumlahIsiStr); err == nil {
			produk.JumlahIsi = jumlahIsi
		}
	}
	if satuan := c.PostForm("satuan"); satuan != "" {
		produk.Satuan = satuan
	}
	if kodeSKU := c.PostForm("kode_sku"); kodeSKU != "" {
		produk.KodeSKU = kodeSKU
	}
	if deskripsi := c.PostForm("deskripsi"); deskripsi != "" {
		produk.Deskripsi = deskripsi
	}
	if kategori := c.PostForm("kategori"); kategori != "" {
		produk.Kategori = kategori
	}
	if hargaStr := c.PostForm("harga"); hargaStr != "" {
		if harga, err := strconv.ParseFloat(hargaStr, 64); err == nil {
			produk.Harga = harga
		}
	}
	form, err := c.MultipartForm()
	if err == nil {
		files := form.File["foto_produk[]"]
		for _, file := range files {
			filename := fmt.Sprintf("%s_%d_%s", produk.ID.String(), time.Now().UnixNano(), file.Filename)
			savePath := filepath.Join("uploads/produk", filename)

			if err := c.SaveUploadedFile(file, savePath); err != nil {
				helper.Error(c, http.StatusInternalServerError, "Gagal menyimpan file", err.Error())
				return
			}
			produk.FotoProduk = append(produk.FotoProduk, model.ProdukFoto{
				ID:       uuid.New(),
				ProdukID: produk.ID,
				URL:      "/uploads/produk/" + filename,
				IsUtama:  false,
			})
		}
	}
	produk.Slug = produk.Nama + "-" + produk.Kemasan + "-" + produk.Kategori
	if err := config.DB.Session(&gorm.Session{FullSaveAssociations: true}).Save(&produk).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal memperbarui produk", err.Error())
		return
	}

	encrypted, err := utils.EncryptAESJSON(produk)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal mengenkripsi data", err.Error())
		return
	}

	helper.Success(c, http.StatusOK, "Produk berhasil diperbarui!", encrypted)
}

func DeleteProduk(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&model.Produk{}, "id = ?", id).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Menghapus Data Produk!", err.Error())
		return
	}
	if err := config.DB.Delete(&model.ProdukFoto{}, "produk_id = ?", id).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Menghapus Foto Produk!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil Menghapus Data Produk!", nil)
}
func DeleteFotoProduk(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&model.ProdukFoto{}, "id = ?", id).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Menghapus Foto Produk!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil Menghapus Foto Produk!", nil)
}

func GetProdukPenjualan(c *gin.Context) {
	now := time.Now()
	tanggal := now.Format("2006-01-02")

	// ambil stok via gRPC
	stokResp, err := grpcclient.GetStokPenjualan(tanggal)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data stok", err.Error())
		return
	}

	// ambil semua gudang via gRPC
	gudangResp, err := grpcclient.GetAllGudang()
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data gudang", err.Error())
		return
	}

	// ambil semua produk dari database
	var produkList []model.Produk
	if err := config.DB.Preload("FotoProduk").Find(&produkList).Error; err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal mengambil data produk", err.Error())
		return
	}

	// struktur respon (flat: produk + gudang + stok)
	type ProdukGudangStok struct {
		model.Produk
		GudangID      string `json:"gudang_id"`
		NamaGudang    string `json:"nama_gudang"`
		AlamatGudang  string `json:"alamat_gudang"`
		StokAkhirBaik int32  `json:"stok_akhir_baik"`
		JmlPenjualan  int32  `json:"jml_penjualan"`
	}

	var hasil []ProdukGudangStok

	// looping produk × gudang
	for _, p := range produkList {
		for _, g := range gudangResp.Gudangs {
			item := ProdukGudangStok{
				Produk:        p,
				GudangID:      g.Id,
				NamaGudang:    g.Nama,
				AlamatGudang:  g.Alamat,
				StokAkhirBaik: 0,
				JmlPenjualan:  0,
			}

			// cari stok berdasarkan produk_id + gudang_id
			for _, stok := range stokResp.StokPenjualan {
				if stok.ProdukId == p.ID.String() && stok.GudangId == g.Id {
					item.StokAkhirBaik = stok.StokAkhirBaik
					item.JmlPenjualan = stok.JmlPenjualan
					break
				}
			}

			hasil = append(hasil, item)
		}
	}

	helper.Success(c, http.StatusOK, "Berhasil Mengambil Data Produk per Gudang!", hasil)
}
