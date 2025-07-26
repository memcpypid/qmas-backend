package controller

import (
	"net/http"
	"produk-service/config"
	"produk-service/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetAllProduk(c *gin.Context) {
	var produk []model.Produk
	config.DB.Find(&produk)
	c.JSON(http.StatusOK, produk)
}

func GetProdukByID(c *gin.Context) {
	id := c.Param("id")
	var produk model.Produk
	if err := config.DB.First(&produk, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk not found"})
		return
	}
	c.JSON(http.StatusOK, produk)
}

func CreateProduk(c *gin.Context) {
	var input model.Produk
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	input.ID = uuid.New()
	if err := config.DB.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create produk"})
		return
	}
	c.JSON(http.StatusCreated, input)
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
