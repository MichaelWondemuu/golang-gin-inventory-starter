package server

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/michaelwondemuu/golang-gin-inventory-starter/internal/config"
	"github.com/michaelwondemuu/golang-gin-inventory-starter/internal/controllers"
	"github.com/michaelwondemuu/golang-gin-inventory-starter/internal/repository"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()
	api := r.Group("/api")
	{
		api.POST("/items", controllers.CreateItem)
		api.POST("/variants", controllers.CreateVariant)
		api.POST("/locations", controllers.CreateLocation)
		api.POST("/inventory/adjust", controllers.AdjustInventory)
		api.GET("/inventory/:variant_id/:location_id", controllers.GetInventory)
		api.GET("/adjustments", controllers.ListAdjustments)
		api.GET("/items", controllers.ListItems)
		api.GET("/items/:id", controllers.GetItem)
		api.GET("/variants", controllers.ListVariants)
		// api.GET("/variants/:id", controllers.GetVariant)
		api.GET("/locations", controllers.ListLocations)
		// api.GET("/locations/:id", controllers.GetLocation)
	}
	return r
}

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if err := repository.InitDB(cfg); err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}

	r := SetupRoutes()
	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Server starting on %s", addr)
	return r.Run(addr)
}