package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/michaelwondemuu/golang-gin-inventory-starter/internal/models"
	"github.com/michaelwondemuu/golang-gin-inventory-starter/internal/repository"
)

func CreateItem(c *gin.Context) {
	fmt.Println("CreateItem", c.Request.Context())
	var item models.Item
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item.ID = uuid.New()
	// TODO: Implement database insert
	c.JSON(http.StatusCreated, item)
}

func CreateVariant(c *gin.Context) {
	var variant models.Variant
	if err := c.ShouldBindJSON(&variant); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	variant.ID = uuid.New()
	// TODO: Implement database insert
	c.JSON(http.StatusCreated, variant)
}

func CreateLocation(c *gin.Context) {
	var location models.Location
	if err := c.ShouldBindJSON(&location); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	location.ID = uuid.New()
	// TODO: Implement database insert
	c.JSON(http.StatusCreated, location)
}

func AdjustInventory(c *gin.Context) {
	var req struct {
		VariantID  uuid.UUID              `json:"variant_id" binding:"required"`
		LocationID uuid.UUID              `json:"location_id" binding:"required"`
		Change     int                    `json:"change" binding:"required"`
		Reason     string                 `json:"reason" binding:"required"`
		Meta       map[string]interface{} `json:"meta,omitempty"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	inv, err := repository.AdjustInventory(c.Request.Context(), req.VariantID, req.LocationID, req.Change, req.Reason, req.Meta)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, inv)
}

func GetInventory(c *gin.Context) {
	variantIDStr := c.Param("variant_id")
	locationIDStr := c.Param("location_id")

	variantID, err := uuid.Parse(variantIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid variant_id"})
		return
	}

	locationID, err := uuid.Parse(locationIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid location_id"})
		return
	}

	inv, err := repository.GetInventory(c.Request.Context(), variantID, locationID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, inv)
}

func ListAdjustments(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "50")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 50
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	adjustments, err := repository.ListAdjustments(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, adjustments)
}

