package models

import "time"

// Category is the domain entity for content categories.
type Category struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name         string    `gorm:"column:name;type:varchar(255);not null" json:"name"`
	Slug         string    `gorm:"column:slug;type:varchar(255);not null;uniqueIndex" json:"slug"`
	DisplayOrder int       `gorm:"column:display_order;default:0" json:"display_order"`
	IsActive     bool      `gorm:"column:is_active;default:true" json:"is_active"`
	ImageURL     *string   `gorm:"column:image_url;type:varchar(1000)" json:"image_url"`
	Description  *string   `gorm:"column:description;type:text" json:"description"`
	CreatedAt    time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (Category) TableName() string { return "categories" }

// Genre is the domain entity for content genres.
type Genre struct {
	ID           int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name         string    `gorm:"column:name;type:varchar(255);not null" json:"name"`
	Slug         string    `gorm:"column:slug;type:varchar(255);not null;uniqueIndex" json:"slug"`
	DisplayOrder int       `gorm:"column:display_order;default:0" json:"display_order"`
	IsActive     bool      `gorm:"column:is_active;default:true" json:"is_active"`
	CreatedAt    time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (Genre) TableName() string { return "genres" }
