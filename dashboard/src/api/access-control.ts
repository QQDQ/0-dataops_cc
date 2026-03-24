// 访问控制模块 API

import request from './request';
import type { ApiResponse, PaginatedResponse, QueryParams } from './types';

/**
 * 用户
 */
export interface User {
  id: string;
  username: string;
  email?: string;
  avatar?: string;
  roles: string[];
  status: 'active' | 'inactive' | 'locked';
  createdAt: number;
  lastLoginAt?: number;
}

/**
 * 角色
 */
export interface Role {
  id: string;
  name: string;
  description?: string;
  permissions: string[];
  createdAt: number;
}

/**
 * 权限
 */
export interface Permission {
  id: string;
  name: string;
  resource: string;
  action: string;
  description?: string;
}

/**
 * 获取用户列表
 */
export const getUsers = (params?: QueryParams): Promise<PaginatedResponse<User>> => {
  return request.get<ApiResponse<PaginatedResponse<User>>>('/access-control/users', { params });
};

/**
 * 创建用户
 */
export const createUser = (data: Partial<User> & { username: string; password: string }): Promise<User> => {
  return request.post<ApiResponse<User>>('/access-control/users', data);
};

/**
 * 更新用户
 */
export const updateUser = (id: string, data: Partial<User>): Promise<User> => {
  return request.put<ApiResponse<User>>(`/access-control/users/${id}`, data);
};

/**
 * 删除用户
 */
export const deleteUser = (id: string): Promise<void> => {
  return request.delete<ApiResponse<void>>(`/access-control/users/${id}`);
};

/**
 * 重置用户密码
 */
export const resetUserPassword = (id: string, newPassword: string): Promise<void> => {
  return request.post<ApiResponse<void>>(`/access-control/users/${id}/reset-password`, { newPassword });
};

/**
 * 获取角色列表
 */
export const getRoles = (params?: QueryParams): Promise<PaginatedResponse<Role>> => {
  return request.get<ApiResponse<PaginatedResponse<Role>>>('/access-control/roles', { params });
};

/**
 * 创建角色
 */
export const createRole = (data: Partial<Role> & { name: string }): Promise<Role> => {
  return request.post<ApiResponse<Role>>('/access-control/roles', data);
};

/**
 * 更新角色
 */
export const updateRole = (id: string, data: Partial<Role>): Promise<Role> => {
  return request.put<ApiResponse<Role>>(`/access-control/roles/${id}`, data);
};

/**
 * 删除角色
 */
export const deleteRole = (id: string): Promise<void> => {
  return request.delete<ApiResponse<void>>(`/access-control/roles/${id}`);
};

/**
 * 获取权限列表
 */
export const getPermissions = (): Promise<Permission[]> => {
  return request.get<ApiResponse<Permission[]>>('/access-control/permissions');
};

