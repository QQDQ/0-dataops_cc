// M1 工业数据建模模块 API

import request from './request';
import type { AssetNode, DeviceTemplate, GroupNode, DeviceNode } from '@/types/m1';
import type { ApiResponse, PaginatedResponse, QueryParams } from './types';

const M1_PREFIX = '/api/v1/m1';

const unwrap = <T>(promise: Promise<any>): Promise<T> => {
  return promise as unknown as Promise<T>;
};

/**
 * 获取资产树
 */
export const getAssets = (): Promise<AssetNode[]> => {
  return unwrap<AssetNode[]>(request.get<ApiResponse<AssetNode[]>>(`${M1_PREFIX}/assets`));
};

/**
 * 获取单个资产节点
 */
export const getAssetById = (id: string): Promise<AssetNode> => {
  return unwrap<AssetNode>(request.get<ApiResponse<AssetNode>>(`${M1_PREFIX}/assets/${id}`));
};

/**
 * 创建组节点
 */
export const createGroup = (data: Partial<GroupNode> & { parentId?: string }): Promise<GroupNode> => {
  return unwrap<GroupNode>(
    request.post<ApiResponse<GroupNode>>(`${M1_PREFIX}/assets/groups`, data)
  );
};

/**
 * 创建设备节点
 */
export const createDevice = (
  data: Partial<DeviceNode> & { parentId: string; templateId?: string }
): Promise<DeviceNode> => {
  return unwrap<DeviceNode>(
    request.post<ApiResponse<DeviceNode>>(`${M1_PREFIX}/assets/devices`, data)
  );
};

/**
 * 更新资产节点
 */
export const updateAsset = (id: string, data: Partial<AssetNode>): Promise<AssetNode> => {
  return unwrap<AssetNode>(
    request.put<ApiResponse<AssetNode>>(`${M1_PREFIX}/assets/${id}`, data)
  );
};

/**
 * 删除资产节点
 */
export const deleteAsset = (id: string): Promise<void> => {
  return unwrap<void>(request.delete<ApiResponse<void>>(`${M1_PREFIX}/assets/${id}`));
};

/**
 * 移动资产节点
 */
export const moveAsset = (id: string, targetParentId: string): Promise<void> => {
  return unwrap<void>(
    request.post<ApiResponse<void>>(`${M1_PREFIX}/assets/${id}/move`, { targetParentId })
  );
};

/**
 * 获取设备模板列表
 */
export const getTemplates = (
  params?: QueryParams
): Promise<PaginatedResponse<DeviceTemplate>> => {
  return unwrap<PaginatedResponse<DeviceTemplate>>(
    request.get<ApiResponse<PaginatedResponse<DeviceTemplate>>>(`${M1_PREFIX}/templates`, {
      params,
    })
  );
};

/**
 * 获取单个设备模板
 */
export const getTemplateById = (id: string): Promise<DeviceTemplate> => {
  return unwrap<DeviceTemplate>(
    request.get<ApiResponse<DeviceTemplate>>(`${M1_PREFIX}/templates/${id}`)
  );
};

/**
 * 创建设备模板
 */
export const createTemplate = (data: Partial<DeviceTemplate>): Promise<DeviceTemplate> => {
  return unwrap<DeviceTemplate>(
    request.post<ApiResponse<DeviceTemplate>>(`${M1_PREFIX}/templates`, data)
  );
};

/**
 * 更新设备模板
 */
export const updateTemplate = (
  id: string,
  data: Partial<DeviceTemplate>
): Promise<DeviceTemplate> => {
  return unwrap<DeviceTemplate>(
    request.put<ApiResponse<DeviceTemplate>>(`${M1_PREFIX}/templates/${id}`, data)
  );
};

/**
 * 删除设备模板
 */
export const deleteTemplate = (id: string): Promise<void> => {
  return unwrap<void>(request.delete<ApiResponse<void>>(`${M1_PREFIX}/templates/${id}`));
};

/**
 * 从模板创建设备
 */
export const createDeviceFromTemplate = (
  templateId: string,
  data: { name: string; parentId: string }
): Promise<DeviceNode> => {
  return unwrap<DeviceNode>(
    request.post<ApiResponse<DeviceNode>>(`${M1_PREFIX}/templates/${templateId}/create-device`, data)
  );
};

/**
 * 验证 IoT 数据点映射
 */
export const validateIotDataMapping = (
  mapping: string
): Promise<{ valid: boolean; message?: string }> => {
  return unwrap<{ valid: boolean; message?: string }>(
    request.post<ApiResponse<{ valid: boolean; message?: string }>>(
      `${M1_PREFIX}/validate/mapping`,
      { mapping }
    )
  );
};

/**
 * MQTT 接入配置
 * 工业数据建模默认只连接一个 Broker
 */
export interface MqttConfig {
  id?: string;
  name: string;
  host: string; // 服务器地址
  port: number; // 端口
  username?: string;
  password?: string;
  clientId?: string;
  qos?: 0 | 1 | 2;
  ssl?: boolean;
  insecureSkipVerify?: boolean;
  certificationRaw?: string; // 客户端证书（Base64）
  privateKeyRaw?: string; // 客户端私钥（Base64）
  rootCARaw?: string; // CA 根证书（Base64）
  hasCertification?: boolean;
  hasPrivateKey?: boolean;
  hasRootCA?: boolean;
  status?: 'connected' | 'disconnected' | 'error' | 'not_configured';
  createdAt?: string;
  updatedAt?: string;
}

export interface MqttStats {
  connected: boolean;
  status: 'connected' | 'disconnected' | 'error' | 'not_configured';
  subscribedTopics?: number;
}

export interface TestMqttResult {
  connected: boolean;
  latency?: string;
  error?: string;
}

/**
 * 获取 MQTT 配置
 */
export const getMqttConfig = (): Promise<MqttConfig | null> => {
  return unwrap<MqttConfig | null>(
    request.get<ApiResponse<MqttConfig | null>>(`${M1_PREFIX}/mqtt/config`)
  );
};

/**
 * 更新 MQTT 配置
 */
export const createMqttConfig = (config: MqttConfig): Promise<MqttConfig> => {
  return unwrap<MqttConfig>(
    request.post<ApiResponse<MqttConfig>>(`${M1_PREFIX}/mqtt/config`, config)
  );
};

export const updateMqttConfig = (id: string, config: MqttConfig): Promise<MqttConfig> => {
  return unwrap<MqttConfig>(
    request.put<ApiResponse<MqttConfig>>(`${M1_PREFIX}/mqtt/config/${id}`, config)
  );
};

export const deleteMqttConfig = (id: string): Promise<void> => {
  return unwrap<void>(request.delete<ApiResponse<void>>(`${M1_PREFIX}/mqtt/config/${id}`));
};

/**
 * 获取 MQTT 运行状态与统计信息
 */
export const getMqttStats = (): Promise<MqttStats> => {
  return unwrap<MqttStats>(
    request.get<ApiResponse<MqttStats>>(`${M1_PREFIX}/mqtt/stats`)
  );
};

/**
 * 测试 MQTT 连接
 */
export const testMqttConnection = (config: MqttConfig): Promise<TestMqttResult> => {
  return unwrap<TestMqttResult>(
    request.post<ApiResponse<TestMqttResult>>(`${M1_PREFIX}/mqtt/test`, config)
  );
};

// ===================== 导入导出 API =====================

/**
 * 导出整个资产树（根级别）
 */
export const exportAssets = (): Promise<any[]> => {
  return unwrap<any[]>(request.get<ApiResponse<any[]>>(`${M1_PREFIX}/export`));
};

/**
 * 导出组节点（包含子节点）
 * @param groupPath 组节点的 devicePath（点号分隔）
 */
export const exportGroup = (groupPath: string): Promise<any> => {
  // groupPath 需要 URL 编码，因为可能包含点号
  return unwrap<any>(
    request.get<ApiResponse<any>>(`${M1_PREFIX}/export/groups/${groupPath}`)
  );
};

/**
 * 导出设备节点
 * @param devicePath 设备节点的 devicePath（点号分隔）
 */
export const exportDevice = (devicePath: string): Promise<any> => {
  return unwrap<any>(
    request.get<ApiResponse<any>>(`${M1_PREFIX}/export/devices/${devicePath}`)
  );
};

/**
 * 导入到根级别（替换整个资产树）
 * @param data 导入的数据数组
 */
export const importRoot = (data: any[]): Promise<void> => {
  return unwrap<void>(
    request.post<ApiResponse<void>>(`${M1_PREFIX}/import`, { nodes: data })
  );
};

/**
 * 导入到指定组节点下
 * @param groupPath 目标组节点的 devicePath（点号分隔）
 * @param data 导入的数据数组
 */
export const importToGroup = (groupPath: string, data: any[]): Promise<void> => {
  return unwrap<void>(
    request.post<ApiResponse<void>>(`${M1_PREFIX}/import/groups/${groupPath}`, { nodes: data })
  );
};
