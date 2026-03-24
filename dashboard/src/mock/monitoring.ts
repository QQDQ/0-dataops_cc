// 监控模块 Mock 数据

import type { AxiosRequestConfig } from 'axios';
import type { MetricData, Alert, DeviceStatus } from '@/api/monitoring';
import { createMockResponse } from './index';

// Mock 监控数据
const mockMetrics: MetricData[] = [];
const mockAlerts: Alert[] = [
  {
    id: 'alert_1',
    level: 'warning',
    title: '设备温度过高',
    message: '设备 Pump-001 温度超过阈值',
    source: 'Pump-001',
    timestamp: Date.now() - 3600000,
    status: 'active',
  },
  {
    id: 'alert_2',
    level: 'error',
    title: '设备离线',
    message: '设备 Fan-001 已离线',
    source: 'Fan-001',
    timestamp: Date.now() - 7200000,
    status: 'active',
  },
];

const mockDeviceStatuses: DeviceStatus[] = [
  {
    deviceId: 'd_pump001',
    deviceName: 'Pump-001',
    status: 'online',
    lastUpdateTime: Date.now(),
    metrics: [
      { name: 'Temperature', value: 45.5, unit: '°C', timestamp: Date.now() },
      { name: 'Pressure', value: 1.2, unit: 'bar', timestamp: Date.now() },
    ],
  },
  {
    deviceId: 'd_fan001',
    deviceName: 'Fan-001',
    status: 'offline',
    lastUpdateTime: Date.now() - 3600000,
    metrics: [],
  },
];

export async function mockMonitoring(
  url: string,
  method: string,
  config: AxiosRequestConfig
): Promise<any> {
  // GET /monitoring/metrics - 获取监控指标
  if (url === '/monitoring/metrics' && method === 'get') {
    const params = config.params || {};
    const { deviceId, startTime, endTime } = params;

    // 生成模拟数据
    const metrics: MetricData[] = [];
    const interval = 60000; // 1分钟
    const now = Date.now();

    for (let time = (startTime || now - 3600000); time <= (endTime || now); time += interval) {
      metrics.push({
        name: 'Temperature',
        value: 20 + Math.random() * 30,
        unit: '°C',
        timestamp: time,
        tags: deviceId ? { deviceId } : undefined,
      });
    }

    return createMockResponse(metrics);
  }

  // GET /monitoring/devices/status - 获取设备状态列表
  if (url === '/monitoring/devices/status' && method === 'get') {
    const params = config.params || {};
    const page = params.page || 1;
    const pageSize = params.pageSize || 10;
    const keyword = params.keyword?.toLowerCase();

    let filtered = mockDeviceStatuses;
    if (keyword) {
      filtered = mockDeviceStatuses.filter(
        (d) => d.deviceName.toLowerCase().includes(keyword)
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

  // GET /monitoring/alerts - 获取告警列表
  if (url === '/monitoring/alerts' && method === 'get') {
    const params = config.params || {};
    const page = params.page || 1;
    const pageSize = params.pageSize || 10;
    const { level, status } = params;

    let filtered = mockAlerts;
    if (level) {
      filtered = filtered.filter((a) => a.level === level);
    }
    if (status) {
      filtered = filtered.filter((a) => a.status === status);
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

  // POST /monitoring/alerts/:id/acknowledge - 确认告警
  const acknowledgeMatch = url.match(/^\/monitoring\/alerts\/([^/]+)\/acknowledge$/);
  if (acknowledgeMatch && method === 'post') {
    const id = acknowledgeMatch[1];
    const alert = mockAlerts.find((a) => a.id === id);
    if (alert) {
      // 这里可以更新告警状态
    }
    return createMockResponse(null);
  }

  // POST /monitoring/alerts/:id/resolve - 解决告警
  const resolveMatch = url.match(/^\/monitoring\/alerts\/([^/]+)\/resolve$/);
  if (resolveMatch && method === 'post') {
    const id = resolveMatch[1];
    const alert = mockAlerts.find((a) => a.id === id);
    if (alert) {
      alert.status = 'resolved';
    }
    return createMockResponse(null);
  }

  return createMockResponse(null);
}

