package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/emqx/dataops-backend/internal/m1/runtime"
	"github.com/emqx/dataops-backend/pkg/httpresponse"
	"github.com/emqx/dataops-backend/pkg/logger"
	"github.com/gin-gonic/gin"
)

// GetLatestValues 获取设备最新值
func (h *M1Handler) GetLatestValues(c *gin.Context) {
	assetID := c.Query("assetId")
	if assetID == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "assetId is required")
		return
	}

	// 通过 HTTP 调用 M1 Service 内部接口获取数据
	// TODO: 改为通过 gRPC 调用
	path := fmt.Sprintf("/cache/latest/%s", assetID)
	body, err := h.callM1Service(path)
	if err != nil {
		logger.Errorf("Failed to call M1 service: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to get latest values")
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		logger.Errorf("Failed to parse M1 service response: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to parse response")
		return
	}

	httpresponse.Succeed(c, result)
}

// GetLatestValue 获取单个点位最新值
func (h *M1Handler) GetLatestValue(c *gin.Context) {
	pointID := c.Param("pointId")
	if pointID == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "pointId is required")
		return
	}

	// 通过 HTTP 调用 M1 Service 内部接口获取数据
	// TODO: 改为通过 gRPC 调用
	path := fmt.Sprintf("/cache/latest/point/%s", pointID)
	body, err := h.callM1Service(path)
	if err != nil {
		logger.Errorf("Failed to call M1 service: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to get latest value")
		return
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		logger.Errorf("Failed to parse M1 service response: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to parse response")
		return
	}

	httpresponse.Succeed(c, result)
}

// getCache 获取缓存实例（通过 HTTP 调用 M1 Service 内部接口）
// TODO: 改为通过 gRPC 调用
func (h *M1Handler) getCache() *runtime.LatestValueCache {
	// 临时方案：通过 HTTP 调用 M1 Service 的内部接口
	// 实际应该通过 gRPC 调用 M1 Service
	// 这里返回 nil，实际数据通过 HTTP 调用获取
	return nil
}

// callM1Service 调用 M1 Service 内部接口
func (h *M1Handler) callM1Service(path string) ([]byte, error) {
	m1ServiceAddr := h.config.Services.M1Service
	if m1ServiceAddr == "" {
		m1ServiceAddr = "localhost:8001"
	}

	// 内部 HTTP 端口 = gRPC 端口 + 10000
	internalPort := 18001
	url := fmt.Sprintf("http://localhost:%d/internal/v1%s", internalPort, path)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to call M1 service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("M1 service returned error: %d, %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return body, nil
}

// GetLatestValuesByAsset 获取设备所有点位最新值（内部方法，供 Service 调用）
func GetLatestValuesByAsset(cache *runtime.LatestValueCache, assetID string) map[string]*runtime.LatestValue {
	if cache == nil {
		return make(map[string]*runtime.LatestValue)
	}
	return cache.GetByAsset(assetID)
}

// GetLatestValueByPoint 获取单个点位最新值（内部方法，供 Service 调用）
func GetLatestValueByPoint(cache *runtime.LatestValueCache, pointID string) (*runtime.LatestValue, bool) {
	if cache == nil {
		return nil, false
	}
	return cache.Get(pointID)
}

