// 集成模块 Mock 数据

import type { AxiosRequestConfig } from 'axios';
import type { DataSource, TransformRule, DataFlow } from '@/api/integration';
import { createMockResponse, createMockError } from './index';

// Mock 数据存储
let mockDataSources: DataSource[] = [
  {
    id: 'ds_1',
    name: 'MQTT Broker',
    type: 'mqtt',
    config: {
      host: 'broker.example.com',
      port: 1883,
      username: 'admin',
      password: '******',
    },
    status: 'connected',
    createdAt: Date.now() - 86400000 * 7,
    updatedAt: Date.now() - 3600000,
  },
  {
    id: 'ds_2',
    name: 'HTTP API',
    type: 'http',
    config: {
      url: 'https://api.example.com',
      method: 'GET',
      headers: {},
    },
    status: 'connected',
    createdAt: Date.now() - 86400000 * 3,
    updatedAt: Date.now() - 1800000,
  },
];

let mockTransformRules: TransformRule[] = [
  {
    id: 'tr_1',
    name: '温度转换',
    sourceId: 'ds_1',
    script: 'return { temperature: data.temp * 1.8 + 32 };',
    enabled: true,
    createdAt: Date.now() - 86400000 * 5,
  },
];

let mockDataFlows: DataFlow[] = [
  {
    id: 'df_1',
    name: 'MQTT 到数据库',
    description: '将 MQTT 数据写入数据库',
    sourceId: 'ds_1',
    targetId: 'ds_2',
    transformRules: ['tr_1'],
    status: 'running',
    createdAt: Date.now() - 86400000 * 2,
  },
];

export async function mockIntegration(
  url: string,
  method: string,
  config: AxiosRequestConfig
): Promise<any> {
  // 数据源相关 API
  if (url.startsWith('/integration/data-sources')) {
    // GET /integration/data-sources - 获取数据源列表
    if (url === '/integration/data-sources' && method === 'get') {
      const params = config.params || {};
      const page = params.page || 1;
      const pageSize = params.pageSize || 10;
      const keyword = params.keyword?.toLowerCase();

      let filtered = mockDataSources;
      if (keyword) {
        filtered = mockDataSources.filter((ds) =>
          ds.name.toLowerCase().includes(keyword)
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

    // POST /integration/data-sources - 创建数据源
    if (url === '/integration/data-sources' && method === 'post') {
      const data = config.data || {};
      const newDataSource: DataSource = {
        id: `ds_${Date.now()}`,
        name: data.name,
        type: data.type,
        config: data.config,
        status: 'disconnected',
        createdAt: Date.now(),
        updatedAt: Date.now(),
      };
      mockDataSources.push(newDataSource);
      return createMockResponse(newDataSource);
    }

    // PUT /integration/data-sources/:id - 更新数据源
    const dsIdMatch = url.match(/^\/integration\/data-sources\/([^/]+)$/);
    if (dsIdMatch && method === 'put') {
      const id = dsIdMatch[1];
      const index = mockDataSources.findIndex((ds) => ds.id === id);
      if (index === -1) {
        return createMockError('数据源不存在', 404);
      }
      mockDataSources[index] = {
        ...mockDataSources[index],
        ...config.data,
        updatedAt: Date.now(),
      };
      return createMockResponse(mockDataSources[index]);
    }

    // DELETE /integration/data-sources/:id - 删除数据源
    if (dsIdMatch && method === 'delete') {
      const id = dsIdMatch[1];
      const index = mockDataSources.findIndex((ds) => ds.id === id);
      if (index === -1) {
        return createMockError('数据源不存在', 404);
      }
      mockDataSources.splice(index, 1);
      return createMockResponse(null);
    }

    // POST /integration/data-sources/:id/test - 测试连接
    const testMatch = url.match(/^\/integration\/data-sources\/([^/]+)\/test$/);
    if (testMatch && method === 'post') {
      const id = testMatch[1];
      const ds = mockDataSources.find((d) => d.id === id);
      if (!ds) {
        return createMockError('数据源不存在', 404);
      }
      // 模拟测试结果
      const success = Math.random() > 0.3; // 70% 成功率
      return createMockResponse({
        success,
        message: success ? '连接成功' : '连接失败，请检查配置',
      });
    }
  }

  // 数据转换规则相关 API
  if (url.startsWith('/integration/transform-rules')) {
    // GET /integration/transform-rules - 获取转换规则列表
    if (url === '/integration/transform-rules' && method === 'get') {
      const params = config.params || {};
      const page = params.page || 1;
      const pageSize = params.pageSize || 10;

      const start = (page - 1) * pageSize;
      const end = start + pageSize;

      return createMockResponse({
        items: mockTransformRules.slice(start, end),
        total: mockTransformRules.length,
        page,
        pageSize,
      });
    }

    // POST /integration/transform-rules - 创建转换规则
    if (url === '/integration/transform-rules' && method === 'post') {
      const data = config.data || {};
      const newRule: TransformRule = {
        id: `tr_${Date.now()}`,
        name: data.name,
        sourceId: data.sourceId,
        targetId: data.targetId,
        script: data.script,
        enabled: data.enabled !== false,
        createdAt: Date.now(),
      };
      mockTransformRules.push(newRule);
      return createMockResponse(newRule);
    }

    // PUT /integration/transform-rules/:id - 更新转换规则
    const trIdMatch = url.match(/^\/integration\/transform-rules\/([^/]+)$/);
    if (trIdMatch && method === 'put') {
      const id = trIdMatch[1];
      const index = mockTransformRules.findIndex((tr) => tr.id === id);
      if (index === -1) {
        return createMockError('转换规则不存在', 404);
      }
      mockTransformRules[index] = { ...mockTransformRules[index], ...config.data };
      return createMockResponse(mockTransformRules[index]);
    }

    // DELETE /integration/transform-rules/:id - 删除转换规则
    if (trIdMatch && method === 'delete') {
      const id = trIdMatch[1];
      const index = mockTransformRules.findIndex((tr) => tr.id === id);
      if (index === -1) {
        return createMockError('转换规则不存在', 404);
      }
      mockTransformRules.splice(index, 1);
      return createMockResponse(null);
    }
  }

  // 数据流相关 API
  if (url.startsWith('/integration/data-flows')) {
    // GET /integration/data-flows - 获取数据流列表
    if (url === '/integration/data-flows' && method === 'get') {
      const params = config.params || {};
      const page = params.page || 1;
      const pageSize = params.pageSize || 10;

      const start = (page - 1) * pageSize;
      const end = start + pageSize;

      return createMockResponse({
        items: mockDataFlows.slice(start, end),
        total: mockDataFlows.length,
        page,
        pageSize,
      });
    }

    // POST /integration/data-flows - 创建数据流
    if (url === '/integration/data-flows' && method === 'post') {
      const data = config.data || {};
      const newFlow: DataFlow = {
        id: `df_${Date.now()}`,
        name: data.name,
        description: data.description,
        sourceId: data.sourceId,
        targetId: data.targetId,
        transformRules: data.transformRules || [],
        status: 'stopped',
        createdAt: Date.now(),
      };
      mockDataFlows.push(newFlow);
      return createMockResponse(newFlow);
    }

    // PUT /integration/data-flows/:id - 更新数据流
    const dfIdMatch = url.match(/^\/integration\/data-flows\/([^/]+)$/);
    if (dfIdMatch && method === 'put') {
      const id = dfIdMatch[1];
      const index = mockDataFlows.findIndex((df) => df.id === id);
      if (index === -1) {
        return createMockError('数据流不存在', 404);
      }
      mockDataFlows[index] = { ...mockDataFlows[index], ...config.data };
      return createMockResponse(mockDataFlows[index]);
    }

    // DELETE /integration/data-flows/:id - 删除数据流
    if (dfIdMatch && method === 'delete') {
      const id = dfIdMatch[1];
      const index = mockDataFlows.findIndex((df) => df.id === id);
      if (index === -1) {
        return createMockError('数据流不存在', 404);
      }
      mockDataFlows.splice(index, 1);
      return createMockResponse(null);
    }

    // POST /integration/data-flows/:id/start - 启动数据流
    const startMatch = url.match(/^\/integration\/data-flows\/([^/]+)\/start$/);
    if (startMatch && method === 'post') {
      const id = startMatch[1];
      const flow = mockDataFlows.find((df) => df.id === id);
      if (!flow) {
        return createMockError('数据流不存在', 404);
      }
      flow.status = 'running';
      return createMockResponse(null);
    }

    // POST /integration/data-flows/:id/stop - 停止数据流
    const stopMatch = url.match(/^\/integration\/data-flows\/([^/]+)\/stop$/);
    if (stopMatch && method === 'post') {
      const id = stopMatch[1];
      const flow = mockDataFlows.find((df) => df.id === id);
      if (!flow) {
        return createMockError('数据流不存在', 404);
      }
      flow.status = 'stopped';
      return createMockResponse(null);
    }
  }

  return createMockError(`未实现的 API: ${method} ${url}`, 404);
}

