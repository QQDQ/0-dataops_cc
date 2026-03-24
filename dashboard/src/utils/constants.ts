/**
 * 全局常量定义
 */

// 默认语言（根据浏览器语言自动检测）
export const DEFAULT_LANG = navigator.language.includes('zh') ? 'zh' : 'en';

// 分页配置
export const DEFAULT_PAGE_SIZE = 20;
export const PAGE_SIZE_OPTIONS = [10, 20, 50, 100];

// 请求超时时间（毫秒）
export const REQUEST_TIMEOUT = 30000;

// 日期时间格式
export const DATE_FORMAT = 'YYYY-MM-DD';
export const TIME_FORMAT = 'HH:mm:ss';
export const DATETIME_FORMAT = 'YYYY-MM-DD HH:mm:ss';

// 表格配置
export const TABLE_DEFAULT_HEIGHT = 'calc(100vh - 300px)';
export const TABLE_ROW_HEIGHT = 48;

// 文件上传限制
export const MAX_FILE_SIZE = 10 * 1024 * 1024; // 10MB
export const ALLOWED_FILE_TYPES = ['.json', '.csv', '.xlsx'];

// 应用信息
export const APP_NAME = 'EMQX DataOps';
export const APP_VERSION = '1.0.0';

