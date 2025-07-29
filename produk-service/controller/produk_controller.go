package controller

import (
	"fmt"
	"net/http"
	"path/filepath"
	"produk-service/config"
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
	config.DB.Preload("FotoProduk").Find(&produk)
	encrypted, err := utils.EncryptAESJSON(produk)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil Mengambil Data Produk!", encrypted)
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

	// Update field jika dikirim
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

	// Tambahkan foto baru jika ada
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
				IsUtama:  false, // default tidak utama
			})
		}
	}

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
