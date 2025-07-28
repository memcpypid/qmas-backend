package controller

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"produk-service/config"
	"produk-service/helper"
	"produk-service/model"
	"produk-service/utils"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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
	if err := config.DB.First(&produk, "id = ?", id).Error; err != nil {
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
	// Parse form values
	nama := c.PostForm("nama")
	kemasan := c.PostForm("kemasan")
	jumlahIsi, _ := strconv.Atoi(c.PostForm("jumlah_isi"))
	satuan := c.PostForm("satuan")
	kodeSKU := c.PostForm("kode_sku")
	deskripsi := c.PostForm("deskripsi")
	kategori := c.PostForm("kategori")
	harga, _ := strconv.ParseFloat(c.PostForm("harga"), 64)

	// Validasi sederhana (boleh kamu tambahkan validasi lebih lengkap)
	if nama == "" || kodeSKU == "" || kategori == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Field wajib tidak lengkap"})
		return
	}

	// Buat produk baru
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

	// Ambil semua file dari key "foto_produk"
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Gagal membaca form"})
		return
	}

	files := form.File["foto_produk[]"]
	for i, file := range files {
		// Simpan ke folder lokal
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

	// Simpan ke database
	if err := config.DB.Create(&produk).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan produk"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Produk berhasil ditambahkan", "data": produk})
}

func UpdateProduk(c *gin.Context) {
	id := c.Param("id")
	var produk model.Produk
	if err := config.DB.First(&produk, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk not found"})
		return
	}

	if err := c.ShouldBindJSON(&produk); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Save(&produk)
	c.JSON(http.StatusOK, produk)
}

func DeleteProduk(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&model.Produk{}, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete produk"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Produk deleted"})
}

func UploadFotoProduk(c *gin.Context) {
	produkID := c.Param("id")

	// Check if produk exists
	var produk model.Produk
	if err := config.DB.First(&produk, "id = ?", produkID).Error; err != nil {
		helper.Error(c, http.StatusNotFound, "Produk tidak ditemukan", err.Error())
		return
	}

	form, err := c.MultipartForm()
	if err != nil {
		helper.Error(c, http.StatusBadRequest, "Gagal membaca form", err.Error())
		return
	}

	files := form.File["fotos"]
	if len(files) == 0 {
		helper.Error(c, http.StatusBadRequest, "Tidak ada file foto yang diupload", "Field 'fotos' kosong")
		return
	}

	var savedFotos []model.ProdukFoto
	for _, file := range files {
		filename := uuid.New().String() + filepath.Ext(file.Filename)
		dst := fmt.Sprintf("./uploads/produk/%s", filename)

		// Pastikan direktori ada
		if err := os.MkdirAll("./uploads/produk", os.ModePerm); err != nil {
			helper.Error(c, http.StatusInternalServerError, "Gagal membuat direktori", err.Error())
			return
		}

		if err := c.SaveUploadedFile(file, dst); err != nil {
			helper.Error(c, http.StatusInternalServerError, "Gagal menyimpan file", err.Error())
			return
		}

		// Simpan ke database
		foto := model.ProdukFoto{
			ID:       uuid.New(),
			ProdukID: produk.ID,
			URL:      "/uploads/produk/" + filename,
		}
		config.DB.Create(&foto)
		savedFotos = append(savedFotos, foto)
	}

	helper.Success(c, http.StatusCreated, "Foto produk berhasil diupload", savedFotos)
}
