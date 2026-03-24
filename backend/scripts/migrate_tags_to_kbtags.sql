-- 迁移脚本：将 Tags 字段数据迁移到 KBTags，然后删除 Tags 字段
-- 执行时间：2026-02-13

-- 步骤 1: 将 Tags 数据迁移到 KBTags（如果 Tags 有值且 KBTags 为空）
UPDATE asset_nodes 
SET kb_tags = tags 
WHERE tags != '[]' 
  AND tags != '' 
  AND (kb_tags = '[]' OR kb_tags = '' OR kb_tags IS NULL);

-- 步骤 2: 删除 Tags 列
ALTER TABLE asset_nodes DROP COLUMN IF EXISTS tags;
