package logic

import (
	"time"

	"github.com/emqx/dataops-backend/internal/m1/ingestion"
	"github.com/emqx/dataops-backend/internal/m1/runtime"
	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/logger"
)

// Service M1 业务逻辑服务
type Service struct {
	config         *config.Config
	engine         *ingestion.Engine
	cache          *runtime.LatestValueCache
	assetService   *AssetService
	templateService *TemplateService
}

// NewService 创建新的业务逻辑服务
func NewService(cfg *config.Config, engine *ingestion.Engine, cache *runtime.LatestValueCache) *Service {
	s := &Service{
		config: cfg,
		engine: engine,
		cache:  cache,
	}
	s.assetService = NewAssetService(s)
	s.templateService = NewTemplateService(s)
	return s
}

// GetEngine 获取 Ingestion Engine
func (s *Service) GetEngine() *ingestion.Engine {
	return s.engine
}

// GetCache 获取最新值缓存
func (s *Service) GetCache() *runtime.LatestValueCache {
	return s.cache
}

// GetAssetService 获取资产管理服务
func (s *Service) GetAssetService() *AssetService {
	return s.assetService
}

// GetTemplateService 获取模板管理服务
func (s *Service) GetTemplateService() *TemplateService {
	return s.templateService
}

// RefreshTopicIndex 刷新 Topic 索引（点位变更时调用）
func (s *Service) RefreshTopicIndex() {
	if s.engine != nil {
		s.engine.RefreshTopicIndex()
		// 同时刷新 MQTT 发布器配置（设备增删改时）
		s.engine.RefreshPublisher()
	}
}

// StartCacheCleanupTicker 启动缓存孤儿清理定时任务（默认 5 分钟），删除命名空间已不存在的缓存条目
func (s *Service) StartCacheCleanupTicker(interval time.Duration) {
	if s.cache == nil || s.assetService == nil || interval <= 0 {
		return
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			paths := s.assetService.GetAllDevicePaths()
			valid := make(map[string]struct{}, len(paths))
			for _, p := range paths {
				valid[p] = struct{}{}
			}
			s.cache.CleanupOrphaned(valid)
		}
	}()
	logger.Infof("Cache orphan cleanup ticker started (interval=%v)", interval)
}

