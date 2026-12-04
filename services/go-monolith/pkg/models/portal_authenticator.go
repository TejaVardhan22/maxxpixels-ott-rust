package models

import "time"

// PortalAuthenticator holds encrypted authenticator material and the last accepted time step.
type PortalAuthenticator struct {
	UserID    int64     `gorm:"primaryKey;autoIncrement:false" json:"-"`
	Secret    []byte    `gorm:"not null" json:"-"`
	Counter   int64     `gorm:"not null" json:"-"`
	CreatedAt time.Time `json:"-"`
}
