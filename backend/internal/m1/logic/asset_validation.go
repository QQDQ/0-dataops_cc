package logic

import (
	"fmt"
	"regexp"

	"github.com/emqx/dataops-backend/internal/m1/model"
	"gorm.io/gorm"
)

// validateNodeName 校验节点名称（符合 MQTT Topic 规范）
func validateNodeName(name string) error {
	if name == "" {
		return fmt.Errorf("节点名称不能为空")
	}
	if len(name) > 64 {
		return fmt.Errorf("节点名称长度不能超过 64 个字符")
	}
	// MQTT Topic 规范：只允许字母、数字、下划线、短横线
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_-]+$`, name)
	if !matched {
		return fmt.Errorf("节点名称只能包含字母、数字、下划线和短横线")
	}
	return nil
}

// validateAlias 校验别名（支持中文）
func validateAlias(alias string) error {
	if alias == "" {
		return nil // 别名可选
	}
	if len(alias) > 64 {
		return fmt.Errorf("别名长度不能超过 64 个字符")
	}
	// 支持中英文、数字、下划线、短横线
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_\-\p{Han}]+$`, alias)
	if !matched {
		return fmt.Errorf("别名只能包含字母、数字、下划线、短横线和中文")
	}
	return nil
}

// checkSiblingNameUnique 检查同层级名称唯一性
func (s *AssetService) checkSiblingNameUnique(db *gorm.DB, name string, parentID *string, excludeID string) error {
	query := db.Where("name = ?", name)

	// 同一父节点下
	if parentID == nil || *parentID == "" {
		query = query.Where("parent_id IS NULL OR parent_id = ''")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}

	// 排除自身（更新时使用）
	if excludeID != "" {
		query = query.Where("id != ?", excludeID)
	}

	var count int64
	if err := query.Model(&model.AssetNode{}).Count(&count).Error; err != nil {
		return fmt.Errorf("查询同层级节点失败: %w", err)
	}

	if count > 0 {
		return fmt.Errorf("同层级下已存在名称为 '%s' 的节点", name)
	}

	return nil
}
