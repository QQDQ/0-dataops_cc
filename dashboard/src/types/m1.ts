// M1 模块类型定义

export type NodeType = 'group' | 'device';

export type IotDataType = 'measurement' | 'computed-formula' | 'computed-window';

export interface BaseNode {
  id: string;
  type: NodeType;
  name: string;
  alias?: string;        // 别名，支持中文
  namespace?: string;    // MQTT topic 路径，如 "factory1/workshop1/device1"
  devicePath?: string;   // UNS 路径（点号分隔），如 "factory1.workshop1.device1"
  description?: string;
  metadata: Record<string, string>;
  createdAt?: number;    // Unix 毫秒时间戳
  updatedAt?: number;    // Unix 毫秒时间戳
}

export interface GroupNode extends BaseNode {
  type: 'group';
  children: AssetNode[];
}

export interface DeviceNode extends BaseNode {
  type: 'device';
  source: 'direct' | 'template';
  templateId?: string;
  iotData: IotDataPoint[];
  kbTags: string[];
  mqttPublishEnabled?: boolean;   // MQTT 发布开关
  mqttPublishInterval?: number;   // MQTT 发布间隔（秒）
}

export type AssetNode = GroupNode | DeviceNode;

export interface IotDataPoint {
  name: string;
  type: IotDataType;
  dataType: string;
  mapping: string;
  jsonPath?: string;
  description?: string;
}

export interface TemplateParam {
  name: string;
  defaultValue: string;
}

export interface TemplateMetadata {
  key: string;
  value: string;
}

export interface DeviceTemplate {
  id: string;
  name: string;
  description: string;
  params: TemplateParam[];
  metadata: TemplateMetadata[];
  iotData: IotDataPoint[];
  kbTags?: string[]; // 知识库关联标签
}

export interface M1State {
  assets: AssetNode[];
  templates: DeviceTemplate[];
  currentNode: AssetNode | null;
  currentTemplate: DeviceTemplate | null;
}

