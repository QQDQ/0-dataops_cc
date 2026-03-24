<template>
  <div class="node-list-container">
    <!-- 头部 -->
    <div class="list-header">
      <div class="header-left">
        <h2 class="list-title">节点信息</h2>
        <p class="list-subtitle" v-if="selectedNode">
          {{ selectedNode.name }}
        </p>
      </div>
      <el-button
        v-if="selectedNode"
        type="primary"
        :icon="Edit"
        @click="handleEdit"
      >
        编辑
      </el-button>
    </div>

    <!-- 内容区域 -->
    <div class="list-content" v-if="selectedNode">
      <!-- 基本信息 - 两列网格布局 -->
      <div class="info-grid">
        <div class="info-item">
          <span class="info-label">名称</span>
          <div class="info-value-box info-value-with-copy">
            <span class="info-value highlight">{{ selectedNode.name }}</span>
            <el-button type="primary" link size="small" class="copy-btn" @click="copyToClipboard(selectedNode.name)" title="复制">
              <el-icon><DocumentCopy /></el-icon>
            </el-button>
          </div>
        </div>
        <div class="info-item">
          <span class="info-label">别名</span>
          <div class="info-value-box info-value-with-copy">
            <span class="info-value highlight">{{ selectedNode.alias || '' }}</span>
            <el-button type="primary" link size="small" class="copy-btn" @click="copyToClipboard(selectedNode.alias || '')" title="复制">
              <el-icon><DocumentCopy /></el-icon>
            </el-button>
          </div>
        </div>
        <div class="info-item">
          <span class="info-label">类型</span>
          <div class="info-value-box info-value-with-copy">
            <span class="info-value highlight">{{ selectedNode.type === 'group' ? '组节点' : '设备节点' }}</span>
            <el-button type="primary" link size="small" class="copy-btn" @click="copyToClipboard(selectedNode.type === 'group' ? '组节点' : '设备节点')" title="复制">
              <el-icon><DocumentCopy /></el-icon>
            </el-button>
          </div>
        </div>
        <div class="info-item">
          <span class="info-label">ID</span>
          <div class="info-value-box info-value-with-copy">
            <span class="info-value mono">{{ selectedNode.id }}</span>
            <el-button type="primary" link size="small" class="copy-btn" @click="copyToClipboard(selectedNode.id)" title="复制">
              <el-icon><DocumentCopy /></el-icon>
            </el-button>
          </div>
        </div>
        <div class="info-item">
          <span class="info-label">命名空间</span>
          <div class="info-value-box info-value-with-copy">
            <span class="info-value mono">{{ selectedNode.namespace || '-' }}</span>
            <el-button type="primary" link size="small" class="copy-btn" @click="copyToClipboard(selectedNode.namespace || '-')" title="复制">
              <el-icon><DocumentCopy /></el-icon>
            </el-button>
          </div>
        </div>
        <div class="info-item">
          <span class="info-label">路径 (DEVICEPATH)</span>
          <div class="info-value-box info-value-with-copy">
            <span class="info-value mono">{{ devicePath }}</span>
            <el-button type="primary" link size="small" class="copy-btn" @click="copyToClipboard(devicePath)" title="复制">
              <el-icon><DocumentCopy /></el-icon>
            </el-button>
          </div>
        </div>
        <div class="info-item">
          <span class="info-label">创建时间</span>
          <div class="info-value-box plain">
            <span class="info-value">{{ formatTimestamp(selectedNode.createdAt) }}</span>
          </div>
        </div>
        <div class="info-item">
          <span class="info-label">修改时间</span>
          <div class="info-value-box plain">
            <span class="info-value">{{ formatTimestamp(selectedNode.updatedAt) }}</span>
          </div>
        </div>
        <div class="info-item full-width">
          <span class="info-label">描述</span>
          <div class="info-value-box plain">
            <span class="info-value">{{ selectedNode.description || '-' }}</span>
          </div>
        </div>
        <!-- MQTT 发布配置（仅设备节点） -->
        <template v-if="selectedNode.type === 'device'">
          <div class="info-item">
            <span class="info-label">MQTT 发布</span>
            <div class="info-value-box status" :class="{ enabled: deviceNode.mqttPublishEnabled }">
              <span class="info-value">{{ deviceNode.mqttPublishEnabled ? '开启' : '关闭' }}</span>
            </div>
          </div>
          <div class="info-item">
            <span class="info-label">发布间隔</span>
            <div class="info-value-box plain">
              <span class="info-value">{{ deviceNode.mqttPublishInterval || 10 }} 秒</span>
            </div>
          </div>
        </template>
      </div>

      <!-- 元数据 -->
      <div class="info-section">
        <h3 class="section-title">
          <el-icon><Document /></el-icon>
          元数据
          <el-button
            type="primary"
            link
            size="small"
            :icon="Edit"
            class="section-edit-btn"
            @click="openEditMetadata"
          >
            编辑
          </el-button>
        </h3>
        <el-table 
          v-if="metadataTableData.length > 0"
          :data="metadataTableData" 
          border 
          size="small" 
          style="width: 100%"
          :header-cell-style="tableHeaderStyle"
        >
          <el-table-column label="Key" prop="key" width="180" />
          <el-table-column label="Value" prop="value" />
        </el-table>
        <el-empty 
          v-else
          description="暂无元数据" 
          :image-size="48"
        />
      </div>

      <!-- IoT 数据（仅设备节点） -->
      <div class="info-section" v-if="selectedNode.type === 'device'">
        <h3 class="section-title">
          <el-icon><Connection /></el-icon>
          IoT 数据
          <el-button
            type="primary"
            link
            size="small"
            :icon="Edit"
            class="section-edit-btn"
            @click="openEditIotData"
          >
            编辑
          </el-button>
        </h3>
        <el-table 
          v-if="deviceNode.iotData && deviceNode.iotData.length > 0"
          :data="deviceNode.iotData" 
          border 
          size="small" 
          style="width: 100%"
          :header-cell-style="tableHeaderStyle"
        >
          <el-table-column label="名称" prop="name" width="120" />
          <el-table-column label="类型" width="100">
            <template #default="{ row }">
              <el-tag size="small" type="primary">{{ getIotTypeText(row.type) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="数据类型" prop="dataType" width="100" />
          <el-table-column label="映射详情" min-width="160" align="left" show-overflow-tooltip>
            <template #default="{ row }">
              <div class="mapping-cell">
                <code class="mapping-topic">{{ row.mapping }}</code>
                <span v-if="row.jsonPath" class="mapping-path">→ {{ row.jsonPath }}</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column
            label="描述"
            prop="description"
            min-width="140"
            align="left"
            show-overflow-tooltip
            class-name="desc-cell"
          />
        </el-table>
        <el-empty 
          v-else
          description="暂无 IoT 数据" 
          :image-size="48"
        />
      </div>

      <!-- 知识库关联（仅设备节点） -->
      <div class="info-section" v-if="selectedNode.type === 'device'">
        <h3 class="section-title">
          <el-icon><Collection /></el-icon>
          知识库关联
          <el-button
            type="primary"
            link
            size="small"
            :icon="Edit"
            class="section-edit-btn"
            @click="openEditKbTags"
          >
            编辑
          </el-button>
        </h3>
        <div v-if="deviceNode.kbTags && deviceNode.kbTags.length > 0" class="tags-container">
          <el-tag
            v-for="tag in deviceNode.kbTags"
            :key="tag"
            type="info"
          >
            {{ tag }}
          </el-tag>
        </div>
        <el-empty 
          v-else
          description="暂无知识库关联" 
          :image-size="48"
        />
      </div>

      <!-- 子节点（仅组节点） -->
      <div class="info-section" v-if="selectedNode.type === 'group'">
        <h3 class="section-title">
          <el-icon><FolderOpened /></el-icon>
          子节点 ({{ groupNode.children?.length || 0 }})
        </h3>
        <div v-if="groupNode.children && groupNode.children.length > 0" class="children-list">
          <div
            v-for="child in groupNode.children"
            :key="child.id"
            class="child-item"
            @click="handleChildClick(child)"
          >
            <el-icon class="child-icon">
              <component :is="child.type === 'group' ? 'Folder' : 'Monitor'" />
            </el-icon>
            <span class="child-name">{{ child.name }}</span>
            <el-icon class="child-arrow"><ArrowRight /></el-icon>
          </div>
        </div>
        <el-empty 
          v-else
          description="暂无子节点" 
          :image-size="48"
        />
      </div>
    </div>

    <!-- 未选择状态 -->
    <div class="empty-state" v-else>
      <el-empty description="请从左侧选择一个节点查看详情" :image-size="100" />
    </div>

    <!-- 编辑元数据弹窗 -->
    <el-dialog
      v-model="showEditMetadataDialog"
      title="编辑元数据"
      width="520"
      append-to-body
      @open="fillEditMetadata"
      @closed="showEditMetadataDialog = false"
    >
      <div class="edit-metadata-toolbar">
        <el-button type="primary" link size="small" :icon="Plus" @click="addMetadataRow">添加</el-button>
      </div>
      <el-table :data="editMetadataList" border size="small" style="width: 100%; margin-top: 8px">
        <el-table-column label="Key" width="180">
          <template #default="{ row }">
            <el-input v-model="row.key" placeholder="key" size="small" />
          </template>
        </el-table-column>
        <el-table-column label="Value">
          <template #default="{ row }">
            <el-input v-model="row.value" placeholder="value" size="small" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="70" align="center">
          <template #default="{ $index }">
            <el-button type="danger" link size="small" @click="removeMetadataRow($index)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #footer>
        <el-button @click="showEditMetadataDialog = false">取消</el-button>
        <el-button type="primary" @click="saveEditMetadata" :loading="savingMetadata">保存</el-button>
      </template>
    </el-dialog>

    <!-- 编辑 IoT 数据弹窗 -->
    <el-dialog
      v-model="showEditIotDialog"
      title="编辑 IoT 数据"
      width="720"
      append-to-body
      @open="fillEditIotData"
      @closed="showEditIotDialog = false"
    >
      <div class="edit-iot-toolbar">
        <el-button type="primary" link size="small" :icon="Plus" @click="openIotPointForm()">添加数据点</el-button>
      </div>
      <el-table :data="editIotList" border size="small" style="width: 100%; margin-top: 8px">
        <el-table-column label="名称" prop="name" width="120" />
        <el-table-column label="类型" width="100">
          <template #default="{ row }">
            <el-tag size="small">{{ getIotTypeText(row.type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="数据类型" prop="dataType" width="90" />
        <el-table-column label="映射详情" min-width="180" align="left" show-overflow-tooltip>
          <template #default="{ row }">
            <div class="mapping-cell">
              <code class="mapping-topic">{{ row.mapping }}</code>
              <span v-if="row.jsonPath" class="mapping-path">→ {{ row.jsonPath }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column
          label="描述"
          prop="description"
          min-width="140"
          align="left"
          show-overflow-tooltip
          class-name="desc-cell"
        />
        <el-table-column label="操作" width="120" align="center" fixed="right">
          <template #default="{ row, $index }">
            <el-button type="primary" link size="small" @click="openIotPointForm($index, row)">编辑</el-button>
            <el-button type="danger" link size="small" @click="removeIotPoint($index)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <template #footer>
        <el-button @click="showEditIotDialog = false">取消</el-button>
        <el-button type="primary" @click="saveEditIotData" :loading="savingIot">保存</el-button>
      </template>
    </el-dialog>

    <!-- 编辑 IoT 单点表单弹窗 -->
    <el-dialog
      v-model="showIotPointDialog"
      :title="editingIotPointIndex === null ? '添加数据点' : '编辑数据点'"
      width="500"
      append-to-body
    >
      <el-form :model="iotPointForm" label-width="100px" label-position="top">
        <el-form-item label="类型">
          <el-radio-group v-model="iotPointForm.type">
            <el-radio label="measurement">测量数据</el-radio>
            <el-radio label="computed-formula">计算-公式</el-radio>
            <el-radio label="computed-window">计算-时间窗口</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="名称">
          <el-input v-model="iotPointForm.name" placeholder="例如: temp" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input
            v-model="iotPointForm.description"
            type="textarea"
            :rows="2"
            placeholder="请输入描述信息（可选）"
            maxlength="200"
            show-word-limit
          />
        </el-form-item>
        <el-form-item label="数据类型" v-if="iotPointForm.type === 'measurement'">
          <el-select v-model="iotPointForm.dataType" style="width: 100%">
            <el-option label="Integer" value="Integer" />
            <el-option label="Double" value="Double" />
            <el-option label="Boolean" value="Boolean" />
            <el-option label="String" value="String" />
          </el-select>
        </el-form-item>
        <el-form-item :label="iotPointForm.type === 'measurement' ? 'MQTT Topic' : '映射/公式'" v-if="iotPointForm.type !== 'computed-window'">
          <el-input v-model="iotPointForm.mapping" placeholder="Topic 或公式" />
        </el-form-item>
        <el-form-item label="JSON 路径" v-if="iotPointForm.type === 'measurement'">
          <el-input v-model="iotPointForm.jsonPath" placeholder="例如: $.temp (可选)" />
        </el-form-item>
        <template v-if="iotPointForm.type === 'computed-window'">
          <el-form-item label="源数据点">
            <el-select v-model="iotPointForm.sourcePoint" style="width: 100%">
              <el-option
                v-for="p in editIotList.filter((x: IotDataPoint) => x.type === 'measurement')"
                :key="p.name"
                :label="p.name"
                :value="p.name"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="聚合">
            <el-select v-model="iotPointForm.aggFunc" style="width: 100%">
              <el-option label="AVG" value="AVG" />
              <el-option label="MIN" value="MIN" />
              <el-option label="MAX" value="MAX" />
              <el-option label="SUM" value="SUM" />
              <el-option label="COUNT" value="COUNT" />
            </el-select>
          </el-form-item>
          <el-form-item label="时间窗口">
            <el-input v-model="iotPointForm.window" placeholder="例如: 5m, 1h" />
          </el-form-item>
        </template>
      </el-form>
      <template #footer>
        <el-button @click="showIotPointDialog = false">取消</el-button>
        <el-button type="primary" @click="submitIotPoint">确定</el-button>
      </template>
    </el-dialog>

    <!-- 编辑知识库关联弹窗 -->
    <el-dialog
      v-model="showEditKbTagsDialog"
      title="编辑知识库关联"
      width="480"
      append-to-body
      @open="fillEditKbTags"
      @closed="showEditKbTagsDialog = false"
    >
      <el-form label-position="top">
        <el-form-item label="标签（输入后回车添加）">
          <el-select
            v-model="editKbTagsList"
            multiple
            filterable
            allow-create
            default-first-option
            placeholder="输入后回车添加"
            style="width: 100%"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEditKbTagsDialog = false">取消</el-button>
        <el-button type="primary" @click="saveEditKbTags" :loading="savingKbTags">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, reactive } from 'vue';
import dayjs from 'dayjs';
import { ElMessage } from 'element-plus';
import type { AssetNode, DeviceNode, GroupNode, DeviceTemplate, IotDataPoint } from '@/types/m1';
import {
  Edit,
  Plus,
  Document,
  Connection,
  Collection,
  FolderOpened,
  Folder,
  Monitor,
  ArrowRight,
  DocumentCopy,
} from '@element-plus/icons-vue';
import * as m1Api from '@/api/m1';

interface Props {
  node: AssetNode | null;
  templates?: DeviceTemplate[];
}

const props = defineProps<Props>();

const emit = defineEmits<{
  edit: [node: AssetNode];
  'child-click': [node: AssetNode];
  updated: [];
}>();

const selectedNode = computed(() => props.node);
const deviceNode = computed(() => selectedNode.value as DeviceNode);
const groupNode = computed(() => selectedNode.value as GroupNode);

// devicePath 是 namespace 的点号分隔形式
const devicePath = computed(() => {
  if (!selectedNode.value?.namespace) return '-';
  return selectedNode.value.namespace.replace(/\//g, '.');
});

const hasMetadata = computed(() => {
  if (!selectedNode.value) return false;
  const metadata = selectedNode.value.metadata || {};
  return Object.keys(metadata).length > 0;
});

const metadataTableData = computed(() => {
  if (!selectedNode.value || !hasMetadata.value) return [];
  const metadata = selectedNode.value.metadata || {};
  return Object.entries(metadata).map(([key, value]) => ({ key, value }));
});

const tableHeaderStyle = {
  background: '#f8fafc',
  color: '#64748b',
  fontWeight: '500',
  fontSize: '12px',
  textAlign: 'left',
};

const getIotTypeText = (type: string) => {
  const typeMap: Record<string, string> = {
    measurement: '测量数据',
    'computed-formula': '计算-公式',
    'computed-window': '计算-时间窗口',
  };
  return typeMap[type] || type;
};

const handleEdit = () => {
  if (selectedNode.value) {
    emit('edit', selectedNode.value);
  }
};

const handleChildClick = (child: AssetNode) => {
  emit('child-click', child);
};

const formatTimestamp = (timestamp?: number) => {
  if (!timestamp) return '-';
  return dayjs(timestamp).format('YYYY-MM-DD HH:mm:ss');
};

const copyToClipboard = async (text: string) => {
  try {
    await navigator.clipboard.writeText(text);
    ElMessage.success('已复制到剪贴板');
  } catch {
    ElMessage.error('复制失败');
  }
};

// ---------- 编辑元数据 ----------
const showEditMetadataDialog = ref(false);
const editMetadataList = ref<Array<{ key: string; value: string }>>([]);
const savingMetadata = ref(false);

const openEditMetadata = () => {
  showEditMetadataDialog.value = true;
};

const fillEditMetadata = () => {
  const meta = selectedNode.value?.metadata || {};
  editMetadataList.value = Object.entries(meta).map(([key, value]) => ({ key, value }));
  if (editMetadataList.value.length === 0) {
    editMetadataList.value.push({ key: '', value: '' });
  }
};

const addMetadataRow = () => {
  editMetadataList.value.push({ key: '', value: '' });
};

const removeMetadataRow = (index: number) => {
  editMetadataList.value.splice(index, 1);
};

const saveEditMetadata = async () => {
  const metadata: Record<string, string> = {};
  for (const row of editMetadataList.value) {
    if (row.key != null && String(row.key).trim() !== '') {
      metadata[String(row.key).trim()] = row.value != null ? String(row.value) : '';
    }
  }
  if (!selectedNode.value?.id) return;
  savingMetadata.value = true;
  try {
    await m1Api.updateAsset(selectedNode.value.id, { metadata });
    ElMessage.success('保存成功');
    showEditMetadataDialog.value = false;
    emit('updated');
  } catch (e: any) {
    ElMessage.error(e?.message || '保存失败');
  } finally {
    savingMetadata.value = false;
  }
};

// ---------- 编辑 IoT 数据 ----------
const showEditIotDialog = ref(false);
const editIotList = ref<IotDataPoint[]>([]);
const savingIot = ref(false);
const showIotPointDialog = ref(false);
const editingIotPointIndex = ref<number | null>(null);
const iotPointForm = reactive({
  type: 'measurement' as IotDataPoint['type'],
  name: '',
  description: '',
  dataType: 'Double',
  mapping: '',
  jsonPath: '',
  sourcePoint: '',
  aggFunc: 'AVG',
  window: '',
});

const openEditIotData = () => {
  showEditIotDialog.value = true;
};

const fillEditIotData = () => {
  const device = selectedNode.value as DeviceNode | undefined;
  editIotList.value = device?.iotData ? [...device.iotData] : [];
};

const openIotPointForm = (index: number | null = null, row?: IotDataPoint) => {
  editingIotPointIndex.value = index;
  if (row) {
    iotPointForm.type = row.type;
    iotPointForm.name = row.name;
    iotPointForm.description = row.description || '';
    iotPointForm.dataType = row.dataType || 'Double';
    iotPointForm.mapping = row.mapping || '';
    iotPointForm.jsonPath = row.jsonPath || '';
    if (row.type === 'computed-window') {
      const m = row.mapping.match(/^(\w+)\(\[([^\]]+)\],\s*(.+)\)$/);
      if (m) {
        iotPointForm.aggFunc = m[1];
        iotPointForm.sourcePoint = m[2];
        iotPointForm.window = m[3];
      }
    }
  } else {
    iotPointForm.type = 'measurement';
    iotPointForm.name = '';
    iotPointForm.description = '';
    iotPointForm.dataType = 'Double';
    iotPointForm.mapping = '';
    iotPointForm.jsonPath = '';
    iotPointForm.sourcePoint = '';
    iotPointForm.aggFunc = 'AVG';
    iotPointForm.window = '';
  }
  showIotPointDialog.value = true;
};

const submitIotPoint = () => {
  if (!iotPointForm.name?.trim()) {
    ElMessage.warning('请输入名称');
    return;
  }
  let mapping = iotPointForm.mapping;
  if (iotPointForm.type === 'computed-window') {
    if (!iotPointForm.sourcePoint || !iotPointForm.window?.trim()) {
      ElMessage.warning('请填写源数据点和时间窗口');
      return;
    }
    mapping = `${iotPointForm.aggFunc}([${iotPointForm.sourcePoint}], ${iotPointForm.window})`;
  }
  const point: IotDataPoint = {
    name: iotPointForm.name.trim(),
    type: iotPointForm.type,
    dataType: iotPointForm.dataType,
    mapping,
    jsonPath: iotPointForm.jsonPath || undefined,
    description: iotPointForm.description?.trim() || undefined,
  };
  if (editingIotPointIndex.value !== null) {
    editIotList.value.splice(editingIotPointIndex.value, 1, point);
  } else {
    editIotList.value.push(point);
  }
  showIotPointDialog.value = false;
};

const removeIotPoint = (index: number) => {
  editIotList.value.splice(index, 1);
};

const saveEditIotData = async () => {
  if (!selectedNode.value?.id) return;
  savingIot.value = true;
  try {
    await m1Api.updateAsset(selectedNode.value.id, { iotData: editIotList.value });
    ElMessage.success('保存成功');
    showEditIotDialog.value = false;
    emit('updated');
  } catch (e: any) {
    ElMessage.error(e?.message || '保存失败');
  } finally {
    savingIot.value = false;
  }
};

// ---------- 编辑知识库关联 ----------
const showEditKbTagsDialog = ref(false);
const editKbTagsList = ref<string[]>([]);
const savingKbTags = ref(false);

const openEditKbTags = () => {
  showEditKbTagsDialog.value = true;
};

const fillEditKbTags = () => {
  const device = selectedNode.value as DeviceNode | undefined;
  editKbTagsList.value = device?.kbTags ? [...device.kbTags] : [];
};

const saveEditKbTags = async () => {
  if (!selectedNode.value?.id) return;
  savingKbTags.value = true;
  try {
    await m1Api.updateAsset(selectedNode.value.id, { kbTags: editKbTagsList.value });
    ElMessage.success('保存成功');
    showEditKbTagsDialog.value = false;
    emit('updated');
  } catch (e: any) {
    ElMessage.error(e?.message || '保存失败');
  } finally {
    savingKbTags.value = false;
  }
};
</script>

<style lang="scss" scoped>
@import '@/styles/neuronex-variables.scss';

.node-list-container {
  background: #ffffff;
  border-radius: 8px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05);
  overflow: hidden;
  height: 100%;
  display: flex;
  flex-direction: column;
}

.list-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 24px;
  border-bottom: 1px solid $--border-color;
  background: #fafbfc;
}

.header-left {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.list-title {
  font-size: 16px;
  font-weight: 600;
  color: $--text-color-firstary;
  margin: 0;
}

.list-subtitle {
  font-size: 13px;
  color: $--text-color-thirdary;
  margin: 0;
}

.list-content {
  flex: 1;
  overflow-y: auto;
  padding: 20px 24px;
}

// 两列网格布局
.info-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 16px 24px;
  margin-bottom: 28px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 6px;

  &.full-width {
    grid-column: 1 / -1;
  }
}

.info-label {
  font-size: 12px;
  font-weight: 500;
  color: $--text-color-thirdary;
}

.info-value-box {
  background: linear-gradient(135deg, #e8f4fd 0%, #d6eeff 100%);
  border-radius: $--border-radius-small;
  padding: 8px 12px;
  min-height: 36px;
  display: flex;
  align-items: center;

  &.plain {
    background: #f8fafc;
  }

  &.status {
    background: #f1f5f9;
    
    &.enabled {
      background: linear-gradient(135deg, #dcfce7 0%, #bbf7d0 100%);
      
      .info-value {
        color: #15803d;
      }
    }
  }

  &.info-value-with-copy {
    flex-wrap: wrap;
    gap: 4px;

    .info-value {
      flex: 1;
      min-width: 0;
    }

    .copy-btn {
      padding: 2px 4px;
      margin-left: 4px;
      flex-shrink: 0;

      .el-icon {
        font-size: 14px;
      }
    }
  }
}

.info-value {
  font-size: 13px;
  color: $--text-color-firstary;
  word-break: break-all;

  &.highlight {
    color: $--color-primary;
    font-weight: 500;
  }

  &.mono {
    font-family: 'SF Mono', 'Monaco', 'Inconsolata', 'Roboto Mono', monospace;
    font-size: 12px;
    color: $--text-color-secondary;
  }
}

// Section 样式
.info-section {
  margin-bottom: 24px;

  &:last-child {
    margin-bottom: 0;
  }
}

.section-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  font-weight: 600;
  color: $--text-color-secondary;
  margin: 0 0 12px 0;
  padding-bottom: 8px;
  border-bottom: 1px solid $--border-color;

  .el-icon {
    font-size: 14px;
    color: $--color-primary;
  }

  .section-edit-btn {
    margin-left: auto;
  }
}

.edit-metadata-toolbar,
.edit-iot-toolbar {
  margin-bottom: 4px;
}

// 映射详情样式
.mapping-cell {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.mapping-topic {
  font-family: 'SF Mono', 'Monaco', monospace;
  font-size: 12px;
  color: $--text-color-secondary;
  background: #f1f5f9;
  padding: 2px 6px;
  border-radius: 3px;
}

.mapping-path {
  font-size: 12px;
  color: $--text-color-thirdary;
}

// 标签容器
.tags-container {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

// 子节点列表
.children-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.child-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  background: $--base-card-header-bg-color;
  border: 1px solid $--border-color;
  border-radius: $--border-radius-small;
  cursor: pointer;
  transition: background-color 0.15s ease, border-color 0.15s ease;

  &:hover {
    background: $--menu-active-bg-color;
    border-color: $--color-primary;
    
    .child-icon {
      color: $--color-primary;
    }
  }
}

.child-icon {
  font-size: 16px;
  color: $--text-color-thirdary;
  transition: color 0.15s ease;
}

.child-name {
  flex: 1;
  font-size: 13px;
  color: $--text-color-firstary;
  font-weight: 500;
}

.child-arrow {
  font-size: 12px;
  color: #c0c4cc;
}

// 空状态
.empty-state {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 40px 24px;
}

// 表格优化
:deep(.el-table) {
  font-size: 13px;
  
  .el-table__header th {
    padding: 8px 0;
    text-align: left;
  }
  
  .el-table__body td {
    padding: 10px 0;
  }
  
  // 描述列：确保左对齐，长文本省略号 + 悬停 tooltip 显示完整内容
  .desc-cell .cell {
    display: block;
    text-align: left;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

:deep(.el-empty__description) {
  font-size: 13px;
  color: $--text-color-thirdary;
}

:deep(.el-tag) {
  border-radius: 4px;
}
</style>
