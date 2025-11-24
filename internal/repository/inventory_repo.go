package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/michaelwondemuu/golang-gin-inventory-starter/internal/models"
	"gorm.io/gorm"
)

func getInventoryRow(ctx context.Context, variantID, locationID uuid.UUID) (models.Inventory, error) {
	var inv models.Inventory
	err := DB.WithContext(ctx).
		Where("variant_id = ? AND location_id = ?", variantID, locationID).
		First(&inv).Error
	if err != nil {
		return inv, err
	}
	return inv, nil
}

func AdjustInventory(ctx context.Context, variantID, locationID uuid.UUID, change int, reason string, meta map[string]any) (models.Inventory, error) {
	var inv models.Inventory
	
	err := DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Upsert inventory row - create if not exists, then update
		var existingInv models.Inventory
		result := tx.Where("variant_id = ? AND location_id = ?", variantID, locationID).First(&existingInv)
		
		if result.Error == gorm.ErrRecordNotFound {
			// Create new inventory record
			inv = models.Inventory{
				VariantID:  variantID,
				LocationID: locationID,
				Quantity:   0,
				Reserved:   0,
			}
			if err := tx.Create(&inv).Error; err != nil {
				return err
			}
		} else if result.Error != nil {
			return result.Error
		} else {
			inv = existingInv
		}

		// Update quantity
		if err := tx.Model(&inv).
			Update("quantity", gorm.Expr("quantity + ?", change)).
			Update("updated_at", gorm.Expr("now()")).
			Error; err != nil {
			return err
		}

		// Insert adjustment log
		adjustment := models.InventoryAdjustment{
			VariantID:  variantID,
			LocationID: locationID,
			Change:     change,
			Reason:     reason,
			Meta:       meta,
		}
		if err := tx.Create(&adjustment).Error; err != nil {
			return err
		}

		// Reload inventory to get updated values
		return tx.Where("variant_id = ? AND location_id = ?", variantID, locationID).First(&inv).Error
	})

	if err != nil {
		return models.Inventory{}, err
	}

	return inv, nil
}

func GetInventory(ctx context.Context, variantID, locationID uuid.UUID) (models.Inventory, error) {
	return getInventoryRow(ctx, variantID, locationID)
}

func ListAdjustments(ctx context.Context, limit, offset int) ([]models.InventoryAdjustment, error) {
	var out []models.InventoryAdjustment
	err := DB.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&out).Error
	return out, err
}

func CreateItem(ctx context.Context, item *models.Item) error {
	return DB.WithContext(ctx).Create(item).Error
}

func CreateVariant(ctx context.Context, variant *models.Variant) error {
	return DB.WithContext(ctx).Create(variant).Error
}

func CreateLocation(ctx context.Context, location *models.Location) error {
	return DB.WithContext(ctx).Create(location).Error
}

func ListItems(ctx context.Context) ([]models.Item, error) {
	var items []models.Item
	err := DB.WithContext(ctx).Find(&items).Error
	return items, err
}

func GetItem(ctx context.Context, id uuid.UUID) (models.Item, error) {
	var item models.Item
	err := DB.WithContext(ctx).Where("id = ?", id).First(&item).Error
	return item, err
}

func ListVariants(ctx context.Context) ([]models.Variant, error) {
	var variants []models.Variant
	err := DB.WithContext(ctx).Find(&variants).Error
	return variants, err
}

func ListLocations(ctx context.Context) ([]models.Location, error) {
	var locations []models.Location
	err := DB.WithContext(ctx).Find(&locations).Error
	return locations, err
}
