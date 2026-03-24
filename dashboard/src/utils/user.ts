/**
 * 用户相关工具函数
 * 简化版：只保留token和基础localStorage管理
 */

// LocalStorage Key 常量
export const LOCAL_STORAGE_TOKEN_KEY = 'token';
export const LOCAL_STORAGE_USER_KEY = 'userInfo';

/**
 * 获取用户token
 */
export const getToken = (): string | null => {
  return window.localStorage.getItem(LOCAL_STORAGE_TOKEN_KEY);
};

/**
 * 设置用户token
 */
export const setToken = (token: string): void => {
  window.localStorage.setItem(LOCAL_STORAGE_TOKEN_KEY, token);
};

/**
 * 清除用户token
 */
export const clearToken = (): void => {
  window.localStorage.removeItem(LOCAL_STORAGE_TOKEN_KEY);
};

/**
 * 获取用户信息
 */
export const getUserInfo = (): any => {
  const userInfo = window.localStorage.getItem(LOCAL_STORAGE_USER_KEY);
  return userInfo ? JSON.parse(userInfo) : null;
};

/**
 * 设置用户信息
 */
export const setUserInfo = (userInfo: any): void => {
  window.localStorage.setItem(LOCAL_STORAGE_USER_KEY, JSON.stringify(userInfo));
};

/**
 * 清除用户信息
 */
export const clearUserInfo = (): void => {
  window.localStorage.removeItem(LOCAL_STORAGE_USER_KEY);
};

/**
 * 清除所有localStorage（登出时使用）
 */
export const clearLocalStorage = (): void => {
  localStorage.clear();
};

/**
 * 退出登录（清除所有用户相关数据）
 */
export const logout = (): void => {
  clearToken();
  clearUserInfo();
  // 可以选择性清除其他数据
  // clearLocalStorage();
};

