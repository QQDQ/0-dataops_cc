// Mock 服务入口

import type { AxiosRequestConfig } from 'axios';
import { mockM1 } from './m1';
import { mockAuth } from './auth';
import { mockMonitoring } from './monitoring';
import { mockAccessControl } from './access-control';
import { mockIntegration } from './integration';
import type { ApiResponse } from '@/api/types';
import request from '@/api/request';

// 是否启用 mock（可以通过环境变量控制）
const ENABLE_MOCK = import.meta.env.VITE_ENABLE_MOCK !== 'false';

// 延迟模拟网络请求
const delay = (ms: number = 300) => new Promise((resolve) => setTimeout(resolve, ms));

// Mock 响应包装器
export function createMockResponse<T>(data: T, code: number = 200, message: string = 'success'): ApiResponse<T> {
  return {
    code,
    message,
    data,
    timestamp: Date.now(),
  };
}

// Mock 错误响应
export function createMockError(message: string, code: number = 500): ApiResponse<null> {
  return {
    code,
    message,
    data: null,
    timestamp: Date.now(),
  };
}

// 注册 mock 拦截器
export function setupMock() {
  if (!ENABLE_MOCK) {
    console.log('[Mock] Mock 服务已禁用');
    return;
  }

  console.log('[Mock] Mock 服务已启用');

  // 拦截 request 实例的请求
  request.interceptors.request.use(
    async (config) => {
      // 只拦截 /api 开头的请求
      const fullUrl = config.url || '';
      const baseURL = config.baseURL || '/api';
      const url = fullUrl.startsWith(baseURL) 
        ? fullUrl.replace(baseURL, '') 
        : fullUrl.startsWith('/api') 
        ? fullUrl.replace('/api', '')
        : fullUrl;

      // 如果不是 API 请求，直接返回
      if (!fullUrl.includes('/api') && !url.startsWith('/m1') && !url.startsWith('/auth') 
          && !url.startsWith('/monitoring') && !url.startsWith('/access-control') 
          && !url.startsWith('/integration')) {
        return config;
      }

      // 标记这是一个需要 Mock 的请求
      (config as any).__needMock = true;
      (config as any).__mockUrl = url;

      return config;
    },
    (error) => {
      return Promise.reject(error);
    }
  );

  // 拦截响应，处理 Mock 请求
  // 这个拦截器需要在 request.ts 的拦截器之前执行
  const originalAdapter = request.defaults.adapter;
  request.defaults.adapter = async (config: any) => {
    // 如果不需要 Mock，使用原始 adapter
    if (!config.__needMock) {
      return originalAdapter!(config);
    }

    const url = config.__mockUrl;
    const method = config.method?.toLowerCase() || 'get';

    try {
      // 模拟网络延迟
      await delay(200 + Math.random() * 300);

      let response: ApiResponse<any>;

      // M1 模块
      if (url.startsWith('/m1')) {
        response = await mockM1(url, method, config);
      }
      // 认证模块
      else if (url.startsWith('/auth')) {
        response = await mockAuth(url, method, config);
      }
      // 监控模块
      else if (url.startsWith('/monitoring')) {
        response = await mockMonitoring(url, method, config);
      }
      // 访问控制模块
      else if (url.startsWith('/access-control')) {
        response = await mockAccessControl(url, method, config);
      }
      // 集成模块
      else if (url.startsWith('/integration')) {
        response = await mockIntegration(url, method, config);
      }
      // 未匹配的路由
      else {
        response = createMockError(`未找到 mock 处理器: ${method} ${url}`, 404);
      }

      console.log('[Mock] 返回响应:', { url, method, response });

      // 创建模拟的 axios 响应对象
      return Promise.resolve({
        data: response,
        status: 200,
        statusText: 'OK',
        headers: {},
        config: config,
      });
    } catch (error: any) {
      console.error('[Mock] 处理失败:', error);
      return Promise.reject(error);
    }
  };
}

export { delay };
