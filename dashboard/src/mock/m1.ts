// M1 模块 Mock 数据

import type { AxiosRequestConfig } from 'axios';
import type { AssetNode, DeviceTemplate, GroupNode, DeviceNode } from '@/types/m1';
import { createMockResponse, createMockError } from './index';
import { getSampleData } from '@/views/m1/data/sampleData';

// 使用内存存储模拟数据库
let mockAssets: AssetNode[] = [...getSampleData().assets];
let mockTemplates: DeviceTemplate[] = [...getSampleData().templates];

console.log('[Mock M1] 初始化 mockAssets，初始数量:', mockAssets.length);

// 递归查找节点
function findNodeById(nodes: AssetNode[], id: string): AssetNode | null {
  for (const node of nodes) {
    if (node.id === id) return node;
    if (node.type === 'group' && node.children) {
      const found = findNodeById(node.children, id);
      if (found) return found;
    }
  }
  return null;
}

// 递归删除节点
function deleteNodeById(nodes: AssetNode[], id: string): boolean {
  for (let i = 0; i < nodes.length; i++) {
    if (nodes[i].id === id) {
      nodes.splice(i, 1);
      return true;
    }
    if (nodes[i].type === 'group' && nodes[i].children) {
      if (deleteNodeById(nodes[i].children, id)) {
        return true;
      }
    }
  }
  return false;
}

export async function mockM1(
  url: string,
  method: string,
  config: AxiosRequestConfig
): Promise<any> {
  // 解析请求数据（可能是 JSON 字符串）
  const parseData = (data: any) => {
    if (typeof data === 'string') {
      try {
        return JSON.parse(data);
      } catch {
        return {};
      }
    }
    return data || {};
  };

  // 资产相关 API
  if (url.startsWith('/m1/assets')) {
    // GET /m1/assets - 获取资产树
    if (url === '/m1/assets' && method === 'get') {
      console.log('[Mock M1] ========== GET /m1/assets ==========');
      console.log('[Mock M1] 当前 mockAssets 有', mockAssets.length, '个根节点');
      console.log('[Mock M1] mockAssets 详细内容:', JSON.parse(JSON.stringify(mockAssets)));
      const response = createMockResponse(mockAssets);
      console.log('[Mock M1] 返回响应 - code:', response.code, ', data.length:', response.data.length);
      console.log('[Mock M1] ========================================');
      return response;
    }

    // GET /m1/assets/:id - 获取单个资产节点
    const assetIdMatch = url.match(/^\/m1\/assets\/([^/]+)$/);
    if (assetIdMatch && method === 'get') {
      const id = assetIdMatch[1];
      const node = findNodeById(mockAssets, id);
      if (!node) {
        return createMockError('资产节点不存在', 404);
      }
      return createMockResponse(node);
    }

    // POST /m1/assets/groups - 创建组节点
    if (url === '/m1/assets/groups' && method === 'post') {
      const data = parseData(config.data);
      console.log('[Mock M1] ========== POST /m1/assets/groups ==========');
      console.log('[Mock M1] 创建组节点请求数据:', data);
      console.log('[Mock M1] 当前 mockAssets 根节点数量:', mockAssets.length);
      
      const newGroup: GroupNode = {
        id: `g_${Date.now()}`,
        type: 'group',
        name: data.name || '新组节点',
        description: data.description || '',
        metadata: data.metadata || {},
        children: [],
      };

      if (data.parentId) {
        const parent = findNodeById(mockAssets, data.parentId);
        if (parent && parent.type === 'group') {
          parent.children.push(newGroup);
          console.log('[Mock M1] ✓ 添加到父节点:', parent.name, ', 父节点现在有', parent.children.length, '个子节点');
        } else {
          console.error('[Mock M1] ✗ 父节点不存在或不是组节点，parentId:', data.parentId);
          return createMockError('父节点不存在或不是组节点', 400);
        }
      } else {
        mockAssets.push(newGroup);
        console.log('[Mock M1] ✓ 添加为根节点，新节点 ID:', newGroup.id);
      }

      console.log('[Mock M1] ✓ 创建成功！当前 mockAssets 有', mockAssets.length, '个根节点');
      console.log('[Mock M1] mockAssets 内容:', mockAssets.map(a => ({ id: a.id, name: a.name, type: a.type })));
      console.log('[Mock M1] ================================================');
      return createMockResponse(newGroup);
    }

    // POST /m1/assets/devices - 创建设备节点
    if (url === '/m1/assets/devices' && method === 'post') {
      const data = parseData(config.data);
      console.log('[Mock M1] ========== POST /m1/assets/devices ==========');
      console.log('[Mock M1] 创建设备节点请求数据:', data);
      
      if (!data.parentId) {
        console.error('[Mock M1] ✗ 缺少 parentId 参数');
        return createMockError('缺少 parentId 参数', 400);
      }

      const parent = findNodeById(mockAssets, data.parentId);
      if (!parent || parent.type !== 'group') {
        console.error('[Mock M1] ✗ 父节点不存在或不是组节点，parentId:', data.parentId);
        return createMockError('父节点不存在或不是组节点', 400);
      }

      const newDevice: DeviceNode = {
        id: `d_${Date.now()}`,
        type: 'device',
        name: data.name || '新设备',
        description: data.description || '',
        source: data.templateId ? 'template' : 'direct',
        templateId: data.templateId,
        metadata: data.metadata || {},
        iotData: data.iotData || [],
        kbTags: data.kbTags || [],
      };

      // 如果从模板创建，复制模板数据
      if (data.templateId) {
        const template = mockTemplates.find((t) => t.id === data.templateId);
        if (template) {
          newDevice.iotData = [...template.iotData];
          console.log('[Mock M1] 从模板创建，复制了', template.iotData.length, '个 IoT 数据点');
        }
      }

      parent.children.push(newDevice);
      console.log('[Mock M1] ✓ 添加到父节点:', parent.name, ', 父节点现在有', parent.children.length, '个子节点');
      console.log('[Mock M1] ✓ 创建成功！新设备 ID:', newDevice.id, ', 名称:', newDevice.name);
      console.log('[Mock M1] ================================================');
      return createMockResponse(newDevice);
    }

    // PUT /m1/assets/:id - 更新资产节点
    if (assetIdMatch && method === 'put') {
      const id = assetIdMatch[1];
      const node = findNodeById(mockAssets, id);
      if (!node) {
        return createMockError('资产节点不存在', 404);
      }

      const data = parseData(config.data);
      Object.assign(node, data);
      return createMockResponse(node);
    }

    // DELETE /m1/assets/:id - 删除资产节点
    if (assetIdMatch && method === 'delete') {
      const id = assetIdMatch[1];
      console.log('[Mock M1] ========== DELETE /m1/assets/:id ==========');
      console.log('[Mock M1] 删除节点 ID:', id);
      console.log('[Mock M1] 删除前 mockAssets 根节点数量:', mockAssets.length);
      
      const deleted = deleteNodeById(mockAssets, id);
      if (!deleted) {
        console.error('[Mock M1] ✗ 节点不存在');
        return createMockError('资产节点不存在', 404);
      }
      
      console.log('[Mock M1] ✓ 删除成功！删除后 mockAssets 根节点数量:', mockAssets.length);
      console.log('[Mock M1] mockAssets 内容:', mockAssets.map(a => ({ id: a.id, name: a.name, type: a.type })));
      console.log('[Mock M1] ================================================');
      return createMockResponse(null);
    }

    // POST /m1/assets/:id/move - 移动资产节点
    const moveMatch = url.match(/^\/m1\/assets\/([^/]+)\/move$/);
    if (moveMatch && method === 'post') {
      const id = moveMatch[1];
      const node = findNodeById(mockAssets, id);
      if (!node) {
        return createMockError('资产节点不存在', 404);
      }

      const { targetParentId } = parseData(config.data);
      if (targetParentId) {
        const targetParent = findNodeById(mockAssets, targetParentId);
        if (!targetParent || targetParent.type !== 'group') {
          return createMockError('目标父节点不存在或不是组节点', 400);
        }
        // 从原位置删除
        deleteNodeById(mockAssets, id);
        // 添加到新位置
        targetParent.children.push(node);
      }

      return createMockResponse(null);
    }
  }

  // 模板相关 API
  if (url.startsWith('/m1/templates')) {
    // GET /m1/templates - 获取模板列表
    if (url === '/m1/templates' && method === 'get') {
      const params = config.params || {};
      const keyword = params.keyword?.toLowerCase();
      let filtered = mockTemplates;

      if (keyword) {
        filtered = mockTemplates.filter(
          (t) =>
            t.name.toLowerCase().includes(keyword) ||
            t.description?.toLowerCase().includes(keyword)
        );
      }

      const page = params.page || 1;
      const pageSize = params.pageSize || 10;
      const start = (page - 1) * pageSize;
      const end = start + pageSize;

      return createMockResponse({
        items: filtered.slice(start, end),
        total: filtered.length,
        page,
        pageSize,
      });
    }

    // GET /m1/templates/:id - 获取单个模板
    const templateIdMatch = url.match(/^\/m1\/templates\/([^/]+)$/);
    if (templateIdMatch && method === 'get') {
      const id = templateIdMatch[1];
      const template = mockTemplates.find((t) => t.id === id);
      if (!template) {
        return createMockError('模板不存在', 404);
      }
      return createMockResponse(template);
    }

    // POST /m1/templates - 创建模板
    if (url === '/m1/templates' && method === 'post') {
      const data = parseData(config.data);
      const newTemplate: DeviceTemplate = {
        id: `tpl_${Date.now()}`,
        name: data.name || '新模板',
        description: data.description || '',
        params: data.params || [],
        metadata: data.metadata || [],
        iotData: data.iotData || [],
      };
      mockTemplates.push(newTemplate);
      return createMockResponse(newTemplate);
    }

    // PUT /m1/templates/:id - 更新模板
    if (templateIdMatch && method === 'put') {
      const id = templateIdMatch[1];
      const index = mockTemplates.findIndex((t) => t.id === id);
      if (index === -1) {
        return createMockError('模板不存在', 404);
      }

      const data = parseData(config.data);
      mockTemplates[index] = { ...mockTemplates[index], ...data };
      return createMockResponse(mockTemplates[index]);
    }

    // DELETE /m1/templates/:id - 删除模板
    if (templateIdMatch && method === 'delete') {
      const id = templateIdMatch[1];
      const index = mockTemplates.findIndex((t) => t.id === id);
      if (index === -1) {
        return createMockError('模板不存在', 404);
      }
      mockTemplates.splice(index, 1);
      return createMockResponse(null);
    }

    // POST /m1/templates/:id/create-device - 从模板创建设备
    const createDeviceMatch = url.match(/^\/m1\/templates\/([^/]+)\/create-device$/);
    if (createDeviceMatch && method === 'post') {
      const templateId = createDeviceMatch[1];
      const template = mockTemplates.find((t) => t.id === templateId);
      if (!template) {
        return createMockError('模板不存在', 404);
      }

      const { parentId, params = {} } = parseData(config.data);
      if (!parentId) {
        return createMockError('缺少 parentId 参数', 400);
      }

      const parent = findNodeById(mockAssets, parentId);
      if (!parent || parent.type !== 'group') {
        return createMockError('父节点不存在或不是组节点', 400);
      }

      // 替换模板中的参数
      const iotData = template.iotData.map((item) => ({
        ...item,
        mapping: item.mapping.replace(/\$\{(\w+)\}/g, (match, key) => {
          return params[key] || match;
        }),
      }));

      const newDevice: DeviceNode = {
        id: `d_${Date.now()}`,
        type: 'device',
        name: params.Device_Name || '新设备',
        description: '',
        source: 'template',
        templateId,
        metadata: {},
        iotData,
        kbTags: [],
      };

      parent.children.push(newDevice);
      return createMockResponse(newDevice);
    }
  }

  // POST /m1/validate/mapping - 验证映射
  if (url === '/m1/validate/mapping' && method === 'post') {
    const { mapping } = parseData(config.data);
    // 简单的验证逻辑
    const valid = typeof mapping === 'string' && mapping.length > 0;
    return createMockResponse({
      valid,
      message: valid ? undefined : '映射不能为空',
    });
  }

  return createMockError(`未实现的 API: ${method} ${url}`, 404);
}

