package controller

import (
	"auth-service/config"
	"auth-service/helper"
	"auth-service/model"
	"auth-service/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Create Wilayah
func CreateWilayah(c *gin.Context) {
	var wilayah model.Wilayah
	if err := c.ShouldBindJSON(&wilayah); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if the Wilayah name already exists
	var existingWilayah model.Wilayah
	if err := config.DB.Where("nama_wilayah = ?", wilayah.NamaWilayah).First(&existingWilayah).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Wilayah name must be unique"})
		return
	}

	// Create the new Wilayah
	if result := config.DB.Create(&wilayah); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": wilayah})
}

// Get All Wilayah
func GetAllWilayah(c *gin.Context) {
	var wilayah []model.Wilayah
	if result := config.DB.Find(&wilayah); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}
	encrypted, err := utils.EncryptAESJSON(wilayah)
	if err != nil {
		helper.Error(c, http.StatusInternalServerError, "Gagal Melakukan Decrypt Data!", err.Error())
		return
	}
	helper.Success(c, http.StatusOK, "Berhasil Mengambil Data!", encrypted)
}

func GetWilayahByID(c *gin.Context) {
	id := c.Param("id")
	var wilayah model.Wilayah

	// Memuat wilayah dan daerah yang terkait
	if result := config.DB.Preload("Daerah").First(&wilayah, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Wilayah not found"})
		return
	}

	helper.Success(c, http.StatusOK, "Berhasil Mengambil Data!", wilayah)
}

// Update Wilayah
func UpdateWilayah(c *gin.Context) {
	id := c.Param("id")
	var wilayah model.Wilayah
	if result := config.DB.First(&wilayah, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Wilayah not found"})
		return
	}

	// Bind the incoming JSON to the wilayah struct
	if err := c.ShouldBindJSON(&wilayah); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update the wilayah in the database
	if result := config.DB.Save(&wilayah); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, wilayah)
}

// Delete Wilayah
func DeleteWilayah(c *gin.Context) {
	id := c.Param("id")
	if result := config.DB.Delete(&model.Wilayah{}, id); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Wilayah deleted"})
}
