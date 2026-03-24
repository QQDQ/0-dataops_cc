// Axios 请求封装

import axios, { AxiosInstance, AxiosResponse, AxiosError } from 'axios';
import type { ApiResponse } from './types';
import { ElMessage } from 'element-plus';
import { apiLogger } from '@/utils/apiLogger';
import router from '@/router';

// 创建 axios 实例
const request: AxiosInstance = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// 请求拦截器
request.interceptors.request.use(
  (config) => {
    // 从 localStorage 获取 token
    const token = localStorage.getItem('token');
    if (token && config.headers) {
      config.headers.Authorization = `Bearer ${token}`;
    }

    // 记录请求日志
    const logId = `${Date.now()}_${Math.random().toString(36).substr(2, 9)}`;
    (config as any).__logId = logId;
    (config as any).__startTime = Date.now();

    apiLogger.addLog({
      method: config.method || 'get',
      url: config.url || '',
      requestData: config.data,
      status: 'pending',
    });

    return config;
  },
  (error: AxiosError) => {
    return Promise.reject(error);
  }
);

// 响应拦截器
request.interceptors.response.use(
  (response: AxiosResponse<any>) => {
    const res = response.data;
    const config = response.config as any;
    const duration = config.__startTime ? Date.now() - config.__startTime : undefined;
    
    // 调试日志
    console.log('[Response Interceptor] 收到响应:', { 
      url: response.config?.url,
      data: res,
      hasError: res && typeof res === 'object' && 'error' in res,
      hasData: res && typeof res === 'object' && 'data' in res
    });
    
    // 检查 HTTP 状态码
    if (response.status !== 200 && response.status !== 201 && response.status !== 204) {
      const errorMsg = res?.message || `请求失败: ${response.status}`;
      ElMessage.error(errorMsg);
      return Promise.reject(new Error(errorMsg));
    }
    
    // 检查响应数据中的 error 字段（新格式：成功 { data: {...} }，失败 { error: 错误码, message: "..." }）
    if (res && typeof res === 'object' && 'error' in res) {
      const errorCode = res.error;
      
      // 如果有 error 字段且不为 0，则视为错误
      if (errorCode !== 0 && errorCode !== undefined && errorCode !== null) {
        const errorMsg = res.message || `请求失败 (错误码: ${errorCode})`;
        
        // 记录错误日志
        apiLogger.addLog({
          method: config.method || 'get',
          url: config.url || '',
          requestData: config.data,
          responseData: res,
          status: 'error',
          statusCode: response.status,
          duration,
          error: errorMsg,
        });
        
        // 对于尚未实现的接口，只在全局层面提示一次，避免各组件重复提示
        if (!errorMsg.includes('未实现的 API')) {
          ElMessage.error(errorMsg);
        }
        
        return Promise.reject(new Error(errorMsg));
      }
    }
    
    // 成功响应：返回 data 字段（如果存在），否则返回整个响应
    const responseData = res?.data !== undefined ? res.data : res;
    
    // 记录成功日志
    apiLogger.addLog({
      method: config.method || 'get',
      url: config.url || '',
      requestData: config.data,
      responseData: responseData,
      status: 'success',
      statusCode: response.status,
      duration,
    });
    
    console.log('[Response Interceptor] 提取数据:', responseData);
    return responseData;
  },
  (error: AxiosError) => {
    const config = error.config as any;
    const duration = config?.__startTime ? Date.now() - config.__startTime : undefined;

    // 处理 HTTP 错误状态码
    let message = '请求失败';
    
    if (error.response) {
      switch (error.response.status) {
        case 401:
          message = '未授权，请重新登录';
          // 清除 token 并跳转到登录页
          localStorage.removeItem('token');
          // 避免在登录页重复跳转
          if (router.currentRoute.value.path !== '/login') {
            router.push({
              path: '/login',
              query: { redirect: router.currentRoute.value.fullPath },
            });
          }
          break;
        case 403:
          message = '拒绝访问';
          break;
        case 404:
          message = '请求地址不存在';
          break;
        case 500:
          message = '服务器内部错误';
          break;
        default:
          message = `请求失败: ${error.response.status}`;
      }
    } else if (error.request) {
      message = '网络连接失败，请检查网络';
    }

    // 记录错误日志
    if (config) {
      apiLogger.addLog({
        method: config.method || 'get',
        url: config.url || '',
        requestData: config.data,
        responseData: error.response?.data,
        status: 'error',
        statusCode: error.response?.status,
        duration,
        error: message,
      });
    }
    
    ElMessage.error(message);
    return Promise.reject(error);
  }
);

export default request;

