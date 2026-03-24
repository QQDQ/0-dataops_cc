// API 日志收集器

export interface ApiLog {
  id: string;
  timestamp: number;
  method: string;
  url: string;
  requestData?: any;
  responseData?: any;
  status: 'pending' | 'success' | 'error';
  statusCode?: number;
  duration?: number;
  error?: string;
}

class ApiLogger {
  private logs: ApiLog[] = [];
  private maxLogs = 100; // 最多保存 100 条日志
  private listeners: Set<(logs: ApiLog[]) => void> = new Set();

  addLog(log: Omit<ApiLog, 'id' | 'timestamp'>) {
    const newLog: ApiLog = {
      ...log,
      id: `${Date.now()}_${Math.random().toString(36).substr(2, 9)}`,
      timestamp: Date.now(),
    };

    this.logs.unshift(newLog);

    // 限制日志数量
    if (this.logs.length > this.maxLogs) {
      this.logs = this.logs.slice(0, this.maxLogs);
    }

    // 通知所有监听器
    this.notifyListeners();
  }

  updateLog(id: string, updates: Partial<ApiLog>) {
    const index = this.logs.findIndex((log) => log.id === id);
    if (index !== -1) {
      this.logs[index] = { ...this.logs[index], ...updates };
      this.notifyListeners();
    }
  }

  getLogs() {
    return [...this.logs];
  }

  clearLogs() {
    this.logs = [];
    this.notifyListeners();
  }

  subscribe(listener: (logs: ApiLog[]) => void) {
    this.listeners.add(listener);
    // 立即调用一次，返回当前日志
    listener(this.getLogs());
    
    // 返回取消订阅函数
    return () => {
      this.listeners.delete(listener);
    };
  }

  private notifyListeners() {
    const logs = this.getLogs();
    this.listeners.forEach((listener) => listener(logs));
  }
}

export const apiLogger = new ApiLogger();

