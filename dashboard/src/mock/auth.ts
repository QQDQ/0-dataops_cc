// 认证模块 Mock 数据

import type { AxiosRequestConfig } from 'axios';
import type { UserInfo, LoginParams, LoginResponse } from '@/api/auth';
import { createMockResponse, createMockError } from './index';

// Mock 用户数据
const mockUsers: Record<string, { password: string; user: UserInfo }> = {
  admin: {
    password: 'admin123',
    user: {
      id: '1',
      username: 'admin',
      email: 'admin@example.com',
      avatar: '',
      roles: ['admin'],
      permissions: ['*'],
    },
  },
  user: {
    password: 'user123',
    user: {
      id: '2',
      username: 'user',
      email: 'user@example.com',
      avatar: '',
      roles: ['user'],
      permissions: ['read'],
    },
  },
};

// 当前登录用户 token
let currentToken: string | null = null;
let currentUser: UserInfo | null = null;

export async function mockAuth(
  url: string,
  method: string,
  config: AxiosRequestConfig
): Promise<any> {
  // POST /auth/login - 登录
  if (url === '/auth/login' && method === 'post') {
    const { username, password } = config.data as LoginParams;

    const userData = mockUsers[username];
    if (!userData || userData.password !== password) {
      return createMockError('用户名或密码错误', 401);
    }

    // 生成 token
    const token = `mock_token_${Date.now()}_${username}`;
    currentToken = token;
    currentUser = userData.user;

    const response: LoginResponse = {
      token,
      user: userData.user,
      expiresIn: 3600 * 24, // 24 小时
    };

    return createMockResponse(response);
  }

  // POST /auth/logout - 登出
  if (url === '/auth/logout' && method === 'post') {
    currentToken = null;
    currentUser = null;
    return createMockResponse(null);
  }

  // GET /auth/me - 获取当前用户信息
  if (url === '/auth/me' && method === 'get') {
    if (!currentUser) {
      return createMockError('未登录', 401);
    }
    return createMockResponse(currentUser);
  }

  // POST /auth/refresh - 刷新 token
  if (url === '/auth/refresh' && method === 'post') {
    if (!currentToken) {
      return createMockError('未登录', 401);
    }

    const newToken = `mock_token_${Date.now()}_refreshed`;
    currentToken = newToken;

    return createMockResponse({
      token: newToken,
      expiresIn: 3600 * 24,
    });
  }

  // POST /auth/change-password - 修改密码
  if (url === '/auth/change-password' && method === 'post') {
    if (!currentUser) {
      return createMockError('未登录', 401);
    }

    const { oldPassword, newPassword } = config.data || {};
    const userData = mockUsers[currentUser.username];

    if (!userData || userData.password !== oldPassword) {
      return createMockError('原密码错误', 400);
    }

    userData.password = newPassword;
    return createMockResponse(null);
  }

  return createMockError(`未实现的 API: ${method} ${url}`, 404);
}

