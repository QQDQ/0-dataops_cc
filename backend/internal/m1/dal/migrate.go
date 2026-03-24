package dal

import (
	"fmt"

	"github.com/emqx/dataops-backend/internal/m1/model"
	"github.com/emqx/dataops-backend/pkg/logger"
	"gorm.io/gorm"
)

// AutoMigrate 执行数据库迁移（创建表结构）
func AutoMigrate(db *gorm.DB) error {
	logger.Info("Starting database migration...")

	// 迁移 M1 相关表
	if err := db.AutoMigrate(
		&model.AssetNode{},
		&model.IotPoint{},
		&model.MqttConnection{},
		&model.DeviceTemplate{},
	); err != nil {
		return err
	}

	// 删除冗余的 tags 列（如果存在）
	// 注意：GORM AutoMigrate 不会删除列，需要手动执行 SQL
	if err := dropTagsColumn(db); err != nil {
		logger.Warnf("Failed to drop tags column (this is OK if column doesn't exist): %v", err)
		// 不返回错误，因为列可能已经不存在
	}

	logger.Info("Database migration completed successfully")
	return nil
}

// dropTagsColumn 删除 asset_nodes 表中的 tags 列（如果存在）
func dropTagsColumn(db *gorm.DB) error {
	// 检查列是否存在
	var exists bool
	err := db.Raw(`
		SELECT EXISTS (
			SELECT 1 
			FROM information_schema.columns 
			WHERE table_name = 'asset_nodes' 
			AND column_name = 'tags'
		)
	`).Scan(&exists).Error

	if err != nil {
		return fmt.Errorf("failed to check if tags column exists: %w", err)
	}

	if !exists {
		logger.Info("tags column does not exist, skipping drop")
		return nil
	}

	// 如果列存在，先迁移数据到 kb_tags（如果 tags 有值且 kb_tags 为空）
	if err := migrateTagsToKBTags(db); err != nil {
		logger.Warnf("Failed to migrate tags to kb_tags: %v", err)
		// 继续执行删除，即使迁移失败
	}

	// 删除列
	if err := db.Exec("ALTER TABLE asset_nodes DROP COLUMN IF EXISTS tags").Error; err != nil {
		return fmt.Errorf("failed to drop tags column: %w", err)
	}

	logger.Info("Successfully dropped tags column from asset_nodes table")
	return nil
}

// migrateTagsToKBTags 将 tags 数据迁移到 kb_tags（如果 tags 有值且 kb_tags 为空）
func migrateTagsToKBTags(db *gorm.DB) error {
	result := db.Exec(`
		UPDATE asset_nodes 
		SET kb_tags = tags 
		WHERE tags != '[]' 
		  AND tags != '' 
		  AND (kb_tags = '[]' OR kb_tags = '' OR kb_tags IS NULL)
	`)

	if result.Error != nil {
		return fmt.Errorf("failed to migrate tags to kb_tags: %w", result.Error)
	}

	if result.RowsAffected > 0 {
		logger.Infof("Migrated tags to kb_tags for %d rows", result.RowsAffected)
	}

	return nil
}

