// 集成模块 API

import request from './request';
import type { ApiResponse, PaginatedResponse, QueryParams } from './types';

/**
 * 数据源
 */
export interface DataSource {
  id: string;
  name: string;
  type: 'mqtt' | 'http' | 'database' | 'file' | 'kafka' | 'other';
  config: Record<string, any>;
  status: 'connected' | 'disconnected' | 'error';
  createdAt: number;
  updatedAt: number;
}

/**
 * 数据转换规则
 */
export interface TransformRule {
  id: string;
  name: string;
  sourceId: string;
  targetId?: string;
  script: string;
  enabled: boolean;
  createdAt: number;
}

/**
 * 数据流
 */
export interface DataFlow {
  id: string;
  name: string;
  description?: string;
  sourceId: string;
  targetId?: string;
  transformRules: string[];
  status: 'running' | 'stopped' | 'error';
  createdAt: number;
}

/**
 * 获取数据源列表
 */
export const getDataSources = (params?: QueryParams): Promise<PaginatedResponse<DataSource>> => {
  return request.get<ApiResponse<PaginatedResponse<DataSource>>>('/integration/data-sources', { params });
};

/**
 * 创建数据源
 */
export const createDataSource = (data: Partial<DataSource> & { name: string; type: string; config: Record<string, any> }): Promise<DataSource> => {
  return request.post<ApiResponse<DataSource>>('/integration/data-sources', data);
};

/**
 * 更新数据源
 */
export const updateDataSource = (id: string, data: Partial<DataSource>): Promise<DataSource> => {
  return request.put<ApiResponse<DataSource>>(`/integration/data-sources/${id}`, data);
};

/**
 * 删除数据源
 */
export const deleteDataSource = (id: string): Promise<void> => {
  return request.delete<ApiResponse<void>>(`/integration/data-sources/${id}`);
};

/**
 * 测试数据源连接
 */
export const testDataSourceConnection = (id: string): Promise<{ success: boolean; message?: string }> => {
  return request.post<ApiResponse<{ success: boolean; message?: string }>>(`/integration/data-sources/${id}/test`);
};

/**
 * 获取数据转换规则列表
 */
export const getTransformRules = (params?: QueryParams): Promise<PaginatedResponse<TransformRule>> => {
  return request.get<ApiResponse<PaginatedResponse<TransformRule>>>('/integration/transform-rules', { params });
};

/**
 * 创建数据转换规则
 */
export const createTransformRule = (data: Partial<TransformRule> & { name: string; sourceId: string; script: string }): Promise<TransformRule> => {
  return request.post<ApiResponse<TransformRule>>('/integration/transform-rules', data);
};

/**
 * 更新数据转换规则
 */
export const updateTransformRule = (id: string, data: Partial<TransformRule>): Promise<TransformRule> => {
  return request.put<ApiResponse<TransformRule>>(`/integration/transform-rules/${id}`, data);
};

/**
 * 删除数据转换规则
 */
export const deleteTransformRule = (id: string): Promise<void> => {
  return request.delete<ApiResponse<void>>(`/integration/transform-rules/${id}`);
};

/**
 * 获取数据流列表
 */
export const getDataFlows = (params?: QueryParams): Promise<PaginatedResponse<DataFlow>> => {
  return request.get<ApiResponse<PaginatedResponse<DataFlow>>>('/integration/data-flows', { params });
};

/**
 * 创建数据流
 */
export const createDataFlow = (data: Partial<DataFlow> & { name: string; sourceId: string }): Promise<DataFlow> => {
  return request.post<ApiResponse<DataFlow>>('/integration/data-flows', data);
};

/**
 * 更新数据流
 */
export const updateDataFlow = (id: string, data: Partial<DataFlow>): Promise<DataFlow> => {
  return request.put<ApiResponse<DataFlow>>(`/integration/data-flows/${id}`, data);
};

/**
 * 删除数据流
 */
export const deleteDataFlow = (id: string): Promise<void> => {
  return request.delete<ApiResponse<void>>(`/integration/data-flows/${id}`);
};

/**
 * 启动数据流
 */
export const startDataFlow = (id: string): Promise<void> => {
  return request.post<ApiResponse<void>>(`/integration/data-flows/${id}/start`);
};

/**
 * 停止数据流
 */
export const stopDataFlow = (id: string): Promise<void> => {
  return request.post<ApiResponse<void>>(`/integration/data-flows/${id}/stop`);
};

