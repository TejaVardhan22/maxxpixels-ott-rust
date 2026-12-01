package models

import (
	"time"
)

// Content is the domain entity for catalog content (movies, series, etc.)
type Content struct {
	ID                   int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Title                string    `gorm:"column:title;type:varchar(500);not null" json:"title"`
	Slug                 string    `gorm:"column:slug;type:varchar(500);not null;uniqueIndex" json:"slug"`
	Description          *string   `gorm:"column:description;type:text" json:"description"`
	ShortDescription     *string   `gorm:"column:short_description;type:text" json:"short_description"`
	ContentType          *string   `gorm:"column:content_type;type:varchar(50);default:'MOVIE'" json:"content_type"`
	Type                 *string   `gorm:"column:type;type:varchar(50);default:'MOVIE'" json:"type"`
	Status               string    `gorm:"column:status;type:varchar(50);not null;default:'PUBLISHED'" json:"status"`
	AccessType           *string   `gorm:"column:access_type;type:varchar(50)" json:"access_type"`
	Monetization         *string   `gorm:"column:monetization;type:varchar(50);default:'FREE'" json:"monetization"`
	RentPrice            *float64  `gorm:"column:rent_price;type:numeric(10,2);default:0" json:"rent_price"`
	ValidityHours        *int      `gorm:"column:validity_hours;default:0" json:"validity_hours"`
	ReleaseYear          *int      `gorm:"column:release_year;default:0" json:"release_year"`
	ReleaseDate          *string   `gorm:"column:release_date;type:varchar(20)" json:"release_date"`
	AgeRating            *string   `gorm:"column:age_rating;type:varchar(50)" json:"age_rating"`
	PosterURL            *string   `gorm:"column:poster_url;type:varchar(1000)" json:"poster_url"`
	BackdropURL          *string   `gorm:"column:backdrop_url;type:varchar(1000)" json:"backdrop_url"`
	LandscapeImageURL    *string   `gorm:"column:landscape_image_url;type:varchar(1000)" json:"landscape_image_url"`
	BannerImageURL       *string   `gorm:"column:banner_image_url;type:varchar(1000)" json:"banner_image_url"`
	TrailerURL           *string   `gorm:"column:trailer_url;type:varchar(1000)" json:"trailer_url"`
	DurationSeconds      *int      `gorm:"column:duration_seconds" json:"duration_seconds"`
	OriginalLanguageCode *string   `gorm:"column:original_language_code;type:varchar(10)" json:"original_language_code"`
	IsPremium            *bool     `gorm:"column:is_premium;default:false" json:"is_premium"`
	IsFeatured           *bool     `gorm:"column:is_featured;default:false" json:"is_featured"`
	IsTrending           *bool     `gorm:"column:is_trending;default:false" json:"is_trending"`
	IsOriginal           *bool     `gorm:"column:is_original;default:false" json:"is_original"`
	ViewCount            *int64    `gorm:"column:view_count;default:0" json:"view_count"`
	ProductionName       *string   `gorm:"column:production_name;type:varchar(255)" json:"production_name"`
	ProducerID           *int64    `gorm:"column:producer_id" json:"producer_id"`
	ContentTypeID        *int64    `gorm:"column:content_type_id" json:"content_type_id"`
	CreatedAt            time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt            time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (Content) TableName() string { return "contents" }

// ContentCategory is the join entity for content <-> categories
type ContentCategory struct {
	ContentID  int64 `gorm:"column:content_id;primaryKey" json:"content_id"`
	CategoryID int64 `gorm:"column:category_id;primaryKey" json:"category_id"`
}

func (ContentCategory) TableName() string { return "content_categories" }

// ContentGenre is the join entity for content <-> genres
type ContentGenre struct {
	ContentID int64 `gorm:"column:content_id;primaryKey" json:"content_id"`
	GenreID   int64 `gorm:"column:genre_id;primaryKey" json:"genre_id"`
}

func (ContentGenre) TableName() string { return "content_genres" }
