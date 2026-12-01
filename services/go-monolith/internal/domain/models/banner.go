package models

import "time"

// Banner is the domain entity for CMS banners.
type Banner struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	ImageURL    *string   `gorm:"column:image_url;type:varchar(1000)" json:"image_url"`
	MobileURL   *string   `gorm:"column:mobile_image_url;type:varchar(1000)" json:"mobile_image_url"`
	Title       *string   `gorm:"column:title;type:varchar(500)" json:"title"`
	Subtitle    *string   `gorm:"column:subtitle;type:varchar(500)" json:"subtitle"`
	TargetURL   *string   `gorm:"column:target_url;type:varchar(1000)" json:"target_url"`
	Placement   *string   `gorm:"column:placement;type:varchar(50)" json:"placement"`
	DisplayOrder int      `gorm:"column:display_order;default:0" json:"display_order"`
	IsActive    bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CreatedAt   time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (Banner) TableName() string { return "banners" }
