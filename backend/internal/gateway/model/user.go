package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID        string    `gorm:"column:id;type:varchar(36);primaryKey"`
	Username  string    `gorm:"column:username;type:varchar(50);uniqueIndex;not null"`
	Password  string    `gorm:"column:password;type:varchar(255);not null"` // bcrypt 加密后的密码
	Email     string    `gorm:"column:email;type:varchar(100);uniqueIndex"`
	Role      string    `gorm:"column:role;type:varchar(20);default:'user'"` // admin, user
	Enabled   bool      `gorm:"column:enabled;type:bool;default:true"`
	LastLoginAt *time.Time `gorm:"column:last_login_at;type:timestamp"`
	LastLoginIP string    `gorm:"column:last_login_ip;type:varchar(45)"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamp"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:timestamp"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;type:timestamp;index"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

