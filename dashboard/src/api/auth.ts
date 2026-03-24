// 认证相关 API

import request from './request';
import type { ApiResponse } from './types';

/**
 * 用户信息
 * 对应后端返回的用户信息结构
 */
export interface UserInfo {
  id: string;
  username: string;
  email?: string;      // 可选字段，后端可能不返回
  avatar?: string;      // 可选字段，后端可能不返回
  roles: string[];      // 后端返回：["admin", "user"]
  permissions?: string[]; // 可选字段，后端当前不返回此字段
}

/**
 * 登录请求参数
 */
export interface LoginParams {
  username: string;
  password: string;
}

/**
 * 登录响应
 */
export interface LoginResponse {
  token: string;
  user: UserInfo;
  expiresIn: number;
}

const AUTH_PREFIX = '/api/v1/auth';

// 类型辅助函数：从 Promise<AxiosResponse<ApiResponse<T>>> 提取为 Promise<T>
const unwrap = <T>(promise: Promise<any>): Promise<T> => {
  return promise as unknown as Promise<T>;
};

/**
 * 用户登录
 * POST /api/v1/auth/login
 */
export const login = (params: LoginParams): Promise<LoginResponse> => {
  return unwrap<LoginResponse>(request.post<ApiResponse<LoginResponse>>(`${AUTH_PREFIX}/login`, params));
};

/**
 * 用户登出
 * POST /api/v1/auth/logout
 */
export const logout = (): Promise<void> => {
  return unwrap<void>(request.post<ApiResponse<void>>(`${AUTH_PREFIX}/logout`));
};

/**
 * 获取当前用户信息
 * GET /api/v1/auth/me
 */
export const getCurrentUser = (): Promise<UserInfo> => {
  return unwrap<UserInfo>(request.get<ApiResponse<UserInfo>>(`${AUTH_PREFIX}/me`));
};

/**
 * 刷新 token
 * POST /api/v1/auth/refresh
 */
export const refreshToken = (): Promise<{ token: string; expiresIn: number }> => {
  return unwrap<{ token: string; expiresIn: number }>(
    request.post<ApiResponse<{ token: string; expiresIn: number }>>(`${AUTH_PREFIX}/refresh`)
  );
};

/**
 * 修改密码
 * POST /api/v1/auth/change-password
 */
export const changePassword = (params: { oldPassword: string; newPassword: string }): Promise<void> => {
  return unwrap<void>(request.post<ApiResponse<void>>(`${AUTH_PREFIX}/change-password`, params));
};

