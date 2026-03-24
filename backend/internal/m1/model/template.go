package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// DeviceTemplate 设备模板
type DeviceTemplate struct {
	ID          string    `gorm:"primaryKey;type:varchar(64)" json:"id"`
	Name        string    `gorm:"type:varchar(64);not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Metadata    string    `gorm:"type:jsonb" json:"metadata"` // JSON 格式的元数据数组
	KBTags      string    `gorm:"column:kb_tags;type:jsonb" json:"kbTags"` // JSON 格式的知识库标签数组
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

// TableName 指定表名
func (DeviceTemplate) TableName() string {
	return "device_templates"
}

// BeforeCreate 创建前钩子
func (t *DeviceTemplate) BeforeCreate(tx *gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.New().String()
	}
	return nil
}

