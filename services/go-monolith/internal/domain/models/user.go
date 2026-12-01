package models

import "time"

// User is the domain entity for users.
type User struct {
	ID             int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	UUID           string    `gorm:"column:uuid;type:varchar(100);not null;uniqueIndex" json:"uuid"`
	Email          string    `gorm:"column:email;type:text;uniqueIndex" json:"email"`
	PasswordHash   string    `gorm:"column:password_hash;type:varchar(255)" json:"-"`
	FullName       *string   `gorm:"column:full_name;type:varchar(255)" json:"full_name"`
	Phone          *string   `gorm:"column:phone;type:varchar(50)" json:"phone"`
	AuthMethod     string    `gorm:"column:auth_method;type:varchar(50);default:'PASSWORD'" json:"auth_method"`
	Status         string    `gorm:"column:status;type:varchar(50);not null;default:'ACTIVE'" json:"status"`
	EmailVerified  bool      `gorm:"column:email_verified;default:false" json:"email_verified"`
	PhoneVerified  bool      `gorm:"column:phone_verified;default:false" json:"phone_verified"`
	AvatarURL      *string   `gorm:"column:avatar_url;type:varchar(1000)" json:"avatar_url"`
	LastLoginAt    *time.Time `gorm:"column:last_login_at" json:"last_login_at"`
	CreatedAt      time.Time `gorm:"column:created_at;default:now()" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at;default:now()" json:"updated_at"`
}

func (User) TableName() string { return "users" }
