package controller

import (
	"auth-service/config"
	"auth-service/model"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Create DataUser
func CreateDataUser(c *gin.Context) {
	var dataUser model.DataUser
	if err := c.ShouldBindJSON(&dataUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	dataUser.ID = uuid.New()
	if err := config.DB.Create(&dataUser).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create data user"})
		return
	}

	c.JSON(http.StatusCreated, dataUser)
}

// Get All DataUser
func GetAllDataUsers(c *gin.Context) {
	var dataUsers []model.DataUser
	if err := config.DB.Preload("Daerah").Preload("Wilayah").Find(&dataUsers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve data users"})
		return
	}

	c.JSON(http.StatusOK, dataUsers)
}

// Get DataUser by ID
func GetDataUserByID(c *gin.Context) {
	id := c.Param("id")
	var dataUser model.DataUser

	if err := config.DB.Preload("Daerah").Preload("Wilayah").
		Where("id = ?", id).First(&dataUser).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data user not found"})
		return
	}

	c.JSON(http.StatusOK, dataUser)
}

// Update DataUser
func UpdateDataUser(c *gin.Context) {
	id := c.Param("id")
	var dataUser model.DataUser

	if err := config.DB.First(&dataUser, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data user not found"})
		return
	}

	if err := c.ShouldBindJSON(&dataUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := config.DB.Save(&dataUser).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update data user"})
		return
	}

	c.JSON(http.StatusOK, dataUser)
}

// Delete DataUser
func DeleteDataUser(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&model.DataUser{}, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete data user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data user deleted successfully"})
}
