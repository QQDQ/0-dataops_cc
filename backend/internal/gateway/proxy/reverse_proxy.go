package proxy

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"

	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/logger"
	"github.com/gin-gonic/gin"
)

// ReverseProxy 反向代理处理器
type ReverseProxy struct {
	// 路径前缀到目标服务的映射
	// 例如: "/api/v1/m1" -> "http://localhost:8001"
	routeMap map[string]string
	// 代理缓存，避免重复创建
	proxyCache map[string]*httputil.ReverseProxy
	mu         sync.RWMutex
}

// NewReverseProxy 创建反向代理实例
func NewReverseProxy(cfg *config.Config) *ReverseProxy {
	rp := &ReverseProxy{
		routeMap:   make(map[string]string),
		proxyCache: make(map[string]*httputil.ReverseProxy),
	}

	// 从配置中构建路由映射
	services := cfg.Services
	if services.M1Service != "" {
		// 约定：HTTP 服务地址 = gRPC 地址的端口 + 10000
		// 例如: localhost:8001 -> http://localhost:18001
		rp.routeMap["/api/v1/m1"] = convertToHTTPAddress(services.M1Service)
	}
	if services.M3Service != "" {
		rp.routeMap["/api/v1/m3"] = convertToHTTPAddress(services.M3Service)
	}
	if services.M4Service != "" {
		rp.routeMap["/api/v1/m4"] = convertToHTTPAddress(services.M4Service)
	}
	if services.M5Service != "" {
		rp.routeMap["/api/v1/m5"] = convertToHTTPAddress(services.M5Service)
	}

	logger.Infof("Reverse proxy routes initialized: %v", rp.routeMap)
	return rp
}

// convertToHTTPAddress 将 gRPC 地址转换为 HTTP 地址
// 例如: "localhost:8001" -> "http://localhost:18001"
// 约定：HTTP 端口 = gRPC 端口 + 10000
func convertToHTTPAddress(grpcAddr string) string {
	// 如果已经是完整 URL，直接返回
	if strings.HasPrefix(grpcAddr, "http://") || strings.HasPrefix(grpcAddr, "https://") {
		return grpcAddr
	}

	// 解析地址
	parts := strings.Split(grpcAddr, ":")
	if len(parts) != 2 {
		// 如果格式不对，返回默认值
		return fmt.Sprintf("http://%s:18001", grpcAddr)
	}

	host := parts[0]
	// 尝试解析端口并加 10000
	var port int
	fmt.Sscanf(parts[1], "%d", &port)
	httpPort := port + 10000

	return fmt.Sprintf("http://%s:%d", host, httpPort)
}

// Proxy 反向代理处理函数
func (rp *ReverseProxy) Proxy(c *gin.Context) {
	path := c.Request.URL.Path

	// 排除特殊路径（这些路径由 Gateway 特殊处理，不应该被代理）
	// 只排除真正需要在 Gateway 中处理的路径：
	// - /api/v1/m1/mqtt/test - 测试连接（需要 Gateway 处理）
	// - /api/v1/m1/mqtt/config* - 配置管理（需要 Gateway 处理加密）
	// - /api/v1/m1/data/latest* - 数据查询（需要调用 M1 内部接口）
	// 其他路径（如 /api/v1/m1/mqtt/stats）应该正常代理到 M1 Service
	if path == "/api/v1/m1/mqtt/test" ||
		strings.HasPrefix(path, "/api/v1/m1/mqtt/config") ||
		strings.HasPrefix(path, "/api/v1/m1/data/latest") {
		// 这些路径应该由 Gateway 的特殊路由处理，如果到达这里说明路由配置有问题
		logger.Warnf("Special path should not reach proxy: %s", path)
		c.JSON(http.StatusNotFound, gin.H{
			"error":   http.StatusNotFound,
			"message": fmt.Sprintf("Route not found: %s", path),
		})
		return
	}

	// 查找匹配的路由前缀
	var matchedPrefix string
	var targetURL string
	for prefix, target := range rp.routeMap {
		if strings.HasPrefix(path, prefix) {
			matchedPrefix = prefix
			targetURL = target
			break
		}
	}

	if matchedPrefix == "" {
		logger.Warnf("No matching route for path: %s", path)
		c.JSON(http.StatusNotFound, gin.H{
			"error":   http.StatusNotFound,
			"message": fmt.Sprintf("No route found for path: %s", path),
		})
		return
	}

	// 解析目标 URL
		remoteURL, err := url.Parse(targetURL)
		if err != nil {
			logger.Errorf("Failed to parse target URL %s: %v", targetURL, err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   http.StatusInternalServerError,
				"message": "Internal server error",
			})
			return
		}

	// 获取或创建反向代理
	proxy := rp.getOrCreateProxy(matchedPrefix, remoteURL)

	// 修改请求路径：移除匹配的前缀
	// 例如: /api/v1/m1/assets -> /assets
	remainingPath := path[len(matchedPrefix):]
	if remainingPath == "" {
		remainingPath = "/"
	}

	// 更新请求 URL
	c.Request.URL.Path = remainingPath
	c.Request.URL.Scheme = remoteURL.Scheme
	c.Request.URL.Host = remoteURL.Host
	c.Request.Host = remoteURL.Host

	logger.Debugf("Proxying request: %s %s -> %s%s", c.Request.Method, path, targetURL, remainingPath)

	// 执行反向代理
	proxy.ServeHTTP(c.Writer, c.Request)
}

// getOrCreateProxy 获取或创建反向代理实例
func (rp *ReverseProxy) getOrCreateProxy(prefix string, targetURL *url.URL) *httputil.ReverseProxy {
	rp.mu.RLock()
	if proxy, ok := rp.proxyCache[prefix]; ok {
		rp.mu.RUnlock()
		return proxy
	}
	rp.mu.RUnlock()

	// 创建新的反向代理
	rp.mu.Lock()
	defer rp.mu.Unlock()

	// 双重检查
	if proxy, ok := rp.proxyCache[prefix]; ok {
		return proxy
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	// 自定义错误处理
	originalErrorHandler := proxy.ErrorHandler
	proxy.ErrorHandler = func(rw http.ResponseWriter, req *http.Request, err error) {
		logger.Errorf("Reverse proxy error for %s: %v", prefix, err)
		if originalErrorHandler != nil {
			originalErrorHandler(rw, req, err)
		} else {
			rw.WriteHeader(http.StatusBadGateway)
			rw.Write([]byte(fmt.Sprintf("Bad Gateway: %v", err)))
		}
	}

	// 优化传输配置
	if transport, ok := proxy.Transport.(*http.Transport); ok {
		transport.ExpectContinueTimeout = 0
		transport.ReadBufferSize = 8192
	}

	rp.proxyCache[prefix] = proxy
	return proxy
}

// RegisterRoute 动态注册路由（可选，用于运行时添加路由）
func (rp *ReverseProxy) RegisterRoute(prefix, targetURL string) error {
	rp.mu.Lock()
	defer rp.mu.Unlock()

	// 验证 URL
	_, err := url.Parse(targetURL)
	if err != nil {
		return fmt.Errorf("invalid target URL: %w", err)
	}

	rp.routeMap[prefix] = targetURL
	// 清除缓存，下次请求时重新创建
	delete(rp.proxyCache, prefix)

	logger.Infof("Registered new route: %s -> %s", prefix, targetURL)
	return nil
}

