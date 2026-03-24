// 监控模块 API

import request from './request';
import type { ApiResponse, PaginatedResponse, QueryParams } from './types';

/**
 * 监控指标数据
 */
export interface MetricData {
  name: string;
  value: number;
  unit: string;
  timestamp: number;
  tags?: Record<string, string>;
}

/**
 * 监控告警
 */
export interface Alert {
  id: string;
  level: 'info' | 'warning' | 'error' | 'critical';
  title: string;
  message: string;
  source: string;
  timestamp: number;
  status: 'active' | 'resolved';
}

/**
 * 设备状态
 */
export interface DeviceStatus {
  deviceId: string;
  deviceName: string;
  status: 'online' | 'offline' | 'error';
  lastUpdateTime: number;
  metrics: MetricData[];
}

/**
 * 获取监控指标数据
 */
export const getMetrics = (params: {
  deviceId?: string;
  metricNames?: string[];
  startTime: number;
  endTime: number;
  interval?: string;
}): Promise<MetricData[]> => {
  return request.get<ApiResponse<MetricData[]>>('/monitoring/metrics', { params });
};

/**
 * 获取设备状态列表
 */
export const getDeviceStatuses = (params?: QueryParams): Promise<PaginatedResponse<DeviceStatus>> => {
  return request.get<ApiResponse<PaginatedResponse<DeviceStatus>>>('/monitoring/devices/status', { params });
};

/**
 * 获取告警列表
 */
export const getAlerts = (params?: QueryParams & { level?: string; status?: string }): Promise<PaginatedResponse<Alert>> => {
  return request.get<ApiResponse<PaginatedResponse<Alert>>>('/monitoring/alerts', { params });
};

/**
 * 确认告警
 */
export const acknowledgeAlert = (id: string): Promise<void> => {
  return request.post<ApiResponse<void>>(`/monitoring/alerts/${id}/acknowledge`);
};

/**
 * 解决告警
 */
export const resolveAlert = (id: string): Promise<void> => {
  return request.post<ApiResponse<void>>(`/monitoring/alerts/${id}/resolve`);
};

