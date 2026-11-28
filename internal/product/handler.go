package product

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler {
	return &Handler{db: db}
}

func (h *Handler) Index(c *gin.Context) {
	var products []Product

	if err := h.db.Find(&products).Error; err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"products": products})
}

func (h *Handler) Show(c *gin.Context) {
	var product Product

	if err := h.db.First(&product, "id = ?", c.Param("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"message": "Data not found."})
			return
		}
		internalError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"products": product})
}

func (h *Handler) Create(c *gin.Context) {
	var product Product

	if err := c.ShouldBindJSON(&product); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "Invalid request payload."})
		return
	}

	product.ID = 0
	if err := h.db.Create(&product).Error; err != nil {
		internalError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"products": product})
}

func (h *Handler) Update(c *gin.Context) {
	var product Product

	if err := c.ShouldBindJSON(&product); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "Invalid request payload."})
		return
	}
	product.ID = 0

	result := h.db.Model(&Product{}).Where("id = ?", c.Param("id")).Updates(&product)
	if result.Error != nil {
		internalError(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"message": "The data failed to update."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "The data has been successfully updated."})
}

func (h *Handler) Delete(c *gin.Context) {
	result := h.db.Where("id = ?", c.Param("id")).Delete(&Product{})
	if result.Error != nil {
		internalError(c, result.Error)
		return
	}
	if result.RowsAffected == 0 {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"message": "An error occurred while attempting to delete the data."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully deleted the data."})
}

func internalError(c *gin.Context, err error) {
	log.Printf("product handler: %v", err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "Internal server error."})
}
