// 访问控制模块 Mock 数据

import type { AxiosRequestConfig } from 'axios';
import type { User, Role, Permission } from '@/api/access-control';
import { createMockResponse, createMockError } from './index';

// Mock 数据存储
let mockUsers: User[] = [
  {
    id: '1',
    username: 'admin',
    email: 'admin@example.com',
    avatar: '',
    roles: ['admin'],
    status: 'active',
    createdAt: Date.now() - 86400000 * 30,
    lastLoginAt: Date.now() - 3600000,
  },
  {
    id: '2',
    username: 'user1',
    email: 'user1@example.com',
    avatar: '',
    roles: ['user'],
    status: 'active',
    createdAt: Date.now() - 86400000 * 7,
  },
];

let mockRoles: Role[] = [
  {
    id: '1',
    name: 'admin',
    description: '管理员角色',
    permissions: ['*'],
    createdAt: Date.now() - 86400000 * 30,
  },
  {
    id: '2',
    name: 'user',
    description: '普通用户角色',
    permissions: ['read'],
    createdAt: Date.now() - 86400000 * 30,
  },
];

const mockPermissions: Permission[] = [
  { id: '1', name: '全部权限', resource: '*', action: '*', description: '所有权限' },
  { id: '2', name: '读取', resource: '*', action: 'read', description: '读取权限' },
  { id: '3', name: '写入', resource: '*', action: 'write', description: '写入权限' },
  { id: '4', name: '删除', resource: '*', action: 'delete', description: '删除权限' },
];

export async function mockAccessControl(
  url: string,
  method: string,
  config: AxiosRequestConfig
): Promise<any> {
  // 用户相关 API
  if (url.startsWith('/access-control/users')) {
    // GET /access-control/users - 获取用户列表
    if (url === '/access-control/users' && method === 'get') {
      const params = config.params || {};
      const page = params.page || 1;
      const pageSize = params.pageSize || 10;
      const keyword = params.keyword?.toLowerCase();

      let filtered = mockUsers;
      if (keyword) {
        filtered = mockUsers.filter(
          (u) =>
            u.username.toLowerCase().includes(keyword) ||
            u.email?.toLowerCase().includes(keyword)
        );
      }

      const start = (page - 1) * pageSize;
      const end = start + pageSize;

      return createMockResponse({
        items: filtered.slice(start, end),
        total: filtered.length,
        page,
        pageSize,
      });
    }

    // POST /access-control/users - 创建用户
    if (url === '/access-control/users' && method === 'post') {
      const data = config.data || {};
      const newUser: User = {
        id: `${mockUsers.length + 1}`,
        username: data.username,
        email: data.email,
        avatar: data.avatar,
        roles: data.roles || [],
        status: 'active',
        createdAt: Date.now(),
      };
      mockUsers.push(newUser);
      return createMockResponse(newUser);
    }

    // PUT /access-control/users/:id - 更新用户
    const userIdMatch = url.match(/^\/access-control\/users\/([^/]+)$/);
    if (userIdMatch && method === 'put') {
      const id = userIdMatch[1];
      const index = mockUsers.findIndex((u) => u.id === id);
      if (index === -1) {
        return createMockError('用户不存在', 404);
      }
      mockUsers[index] = { ...mockUsers[index], ...config.data };
      return createMockResponse(mockUsers[index]);
    }

    // DELETE /access-control/users/:id - 删除用户
    if (userIdMatch && method === 'delete') {
      const id = userIdMatch[1];
      const index = mockUsers.findIndex((u) => u.id === id);
      if (index === -1) {
        return createMockError('用户不存在', 404);
      }
      mockUsers.splice(index, 1);
      return createMockResponse(null);
    }

    // POST /access-control/users/:id/reset-password - 重置密码
    const resetPasswordMatch = url.match(/^\/access-control\/users\/([^/]+)\/reset-password$/);
    if (resetPasswordMatch && method === 'post') {
      const id = resetPasswordMatch[1];
      const user = mockUsers.find((u) => u.id === id);
      if (!user) {
        return createMockError('用户不存在', 404);
      }
      // Mock 中不实际存储密码
      return createMockResponse(null);
    }
  }

  // 角色相关 API
  if (url.startsWith('/access-control/roles')) {
    // GET /access-control/roles - 获取角色列表
    if (url === '/access-control/roles' && method === 'get') {
      const params = config.params || {};
      const page = params.page || 1;
      const pageSize = params.pageSize || 10;

      const start = (page - 1) * pageSize;
      const end = start + pageSize;

      return createMockResponse({
        items: mockRoles.slice(start, end),
        total: mockRoles.length,
        page,
        pageSize,
      });
    }

    // POST /access-control/roles - 创建角色
    if (url === '/access-control/roles' && method === 'post') {
      const data = config.data || {};
      const newRole: Role = {
        id: `${mockRoles.length + 1}`,
        name: data.name,
        description: data.description,
        permissions: data.permissions || [],
        createdAt: Date.now(),
      };
      mockRoles.push(newRole);
      return createMockResponse(newRole);
    }

    // PUT /access-control/roles/:id - 更新角色
    const roleIdMatch = url.match(/^\/access-control\/roles\/([^/]+)$/);
    if (roleIdMatch && method === 'put') {
      const id = roleIdMatch[1];
      const index = mockRoles.findIndex((r) => r.id === id);
      if (index === -1) {
        return createMockError('角色不存在', 404);
      }
      mockRoles[index] = { ...mockRoles[index], ...config.data };
      return createMockResponse(mockRoles[index]);
    }

    // DELETE /access-control/roles/:id - 删除角色
    if (roleIdMatch && method === 'delete') {
      const id = roleIdMatch[1];
      const index = mockRoles.findIndex((r) => r.id === id);
      if (index === -1) {
        return createMockError('角色不存在', 404);
      }
      mockRoles.splice(index, 1);
      return createMockResponse(null);
    }
  }

  // GET /access-control/permissions - 获取权限列表
  if (url === '/access-control/permissions' && method === 'get') {
    return createMockResponse(mockPermissions);
  }

  return createMockError(`未实现的 API: ${method} ${url}`, 404);
}

