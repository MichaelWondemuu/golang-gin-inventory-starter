package models

import (
	"time"

	"github.com/google/uuid"
)

type Item struct {
	ID          uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name        string     `gorm:"not null" json:"name"`
	Description *string    `json:"description,omitempty"`
	CreatedAt   time.Time  `gorm:"default:now()" json:"created_at"`
}

type Variant struct {
	ID        uuid.UUID  `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	ItemID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"item_id"`
	Item      Item       `gorm:"foreignKey:ItemID;constraint:OnDelete:CASCADE" json:"-"`
	Name      string     `gorm:"not null" json:"name"`
	SKU       *string    `gorm:"unique" json:"sku,omitempty"`
	Price     *float64   `gorm:"type:numeric(10,2)" json:"price,omitempty"`
	CreatedAt time.Time  `gorm:"default:now()" json:"created_at"`
}

type Location struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	CreatedAt time.Time `gorm:"default:now()" json:"created_at"`
}

type Inventory struct {
	ID         uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	VariantID  uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_variant_location" json:"variant_id"`
	Variant    Variant   `gorm:"foreignKey:VariantID;constraint:OnDelete:CASCADE" json:"-"`
	LocationID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_variant_location" json:"location_id"`
	Location   Location  `gorm:"foreignKey:LocationID;constraint:OnDelete:CASCADE" json:"-"`
	Quantity   int       `gorm:"default:0" json:"quantity"`
	Reserved   int       `gorm:"default:0" json:"reserved"`
	UpdatedAt  time.Time `gorm:"default:now()" json:"updated_at"`
}

type InventoryAdjustment struct {
	ID         uuid.UUID              `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	VariantID  uuid.UUID              `gorm:"type:uuid;not null;index" json:"variant_id"`
	Variant    Variant                `gorm:"foreignKey:VariantID" json:"-"`
	LocationID uuid.UUID              `gorm:"type:uuid;not null;index" json:"location_id"`
	Location   Location               `gorm:"foreignKey:LocationID" json:"-"`
	Change     int                    `gorm:"not null" json:"change"`
	Reason     string                 `gorm:"not null" json:"reason"`
	Meta       map[string]interface{} `gorm:"type:jsonb" json:"meta,omitempty"`
	CreatedAt  time.Time              `gorm:"default:now()" json:"created_at"`
}