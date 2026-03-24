<template>
  <div class="template-info-container">
    <!-- 头部 -->
    <div class="list-header">
      <div class="header-left">
        <h2 class="list-title">模板信息</h2>
        <p class="list-subtitle" v-if="template">
          {{ template.name }}
        </p>
      </div>
      <el-button
        v-if="template"
        type="primary"
        :icon="Edit"
        @click="handleEdit"
      >
        编辑
      </el-button>
    </div>

    <!-- 内容区域 -->
    <div class="list-content" v-if="template">
      <!-- 常规信息 -->
      <div class="info-section">
        <h3 class="section-title">
          <el-icon><InfoFilled /></el-icon>
          常规信息
        </h3>
        <div class="info-grid">
          <div class="info-item">
            <span class="info-label">名称</span>
            <span class="info-value">{{ template.name }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">ID</span>
            <span class="info-value code">{{ template.id }}</span>
          </div>
          <div class="info-item full-width" v-if="template.description">
            <span class="info-label">描述</span>
            <span class="info-value">{{ template.description }}</span>
          </div>
        </div>
      </div>

      <!-- 元数据 -->
      <div class="info-section">
        <h3 class="section-title">
          <el-icon><Document /></el-icon>
          元数据
          <el-button type="primary" link size="small" :icon="Edit" class="section-edit-btn" @click="openEditMetadata">
            编辑
          </el-button>
        </h3>
        <el-table v-if="metadataTableData.length > 0" :data="metadataTableData" border size="small" style="width: 100%">
          <el-table-column label="Key" prop="key" width="150" />
          <el-table-column label="Value" prop="value" />
        </el-table>
        <el-empty v-else description="暂无元数据" :image-size="48" />
      </div>

      <!-- IoT 数据 -->
      <div class="info-section">
        <h3 class="section-title">
          <el-icon><Connection /></el-icon>
          IoT 数据
          <el-button type="primary" link size="small" :icon="Edit" class="section-edit-btn" @click="openEditIotData">
            编辑
          </el-button>
        </h3>
        <el-table
          v-if="template.iotData && template.iotData.length > 0"
          :data="template.iotData"
          border
          size="small"
          style="width: 100%"
          :header-cell-style="tableHeaderStyle"
        >
          <el-table-column label="名称" prop="name" width="150" align="left" />
          <el-table-column label="类型" width="120">
            <template #default="{ row }">
              <el-tag size="small" type="primary">{{ getIotTypeText(row.type) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="数据类型" prop="dataType" width="120" align="left" />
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
        <el-empty v-else description="暂无 IoT 数据" :image-size="48" />
      </div>

      <!-- 知识库关联 -->
      <div class="info-section">
        <h3 class="section-title">
          <el-icon><Collection /></el-icon>
          知识库关联
          <el-button type="primary" link size="small" :icon="Edit" class="section-edit-btn" @click="openEditKbTags">
            编辑
          </el-button>
        </h3>
        <div v-if="template.kbTags && template.kbTags.length > 0" class="tags-container">
          <el-tag
            v-for="tag in template.kbTags"
            :key="tag"
            style="margin-right: 8px; margin-bottom: 8px"
          >
            {{ tag }}
          </el-tag>
        </div>
        <el-empty v-else description="暂无知识库关联" :image-size="48" />
      </div>
    </div>

    <!-- 未选择状态 -->
    <div class="empty-state" v-else>
      <el-empty description="请从左侧选择一个模板查看详情" :image-size="120" />
    </div>

    <!-- 编辑元数据弹窗（模板为 key-value 数组） -->
    <el-dialog
      v-model="showEditMetadataDialog"
      title="编辑元数据"
      width="520"
      append-to-body
      @open="fillEditMetadata"
      @closed="showEditMetadataDialog = false"
    >
      <div class="edit-toolbar">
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
      <div class="edit-toolbar">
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
import { ElMessage } from 'element-plus';
import type { DeviceTemplate, IotDataPoint } from '@/types/m1';
import {
  Edit,
  Plus,
  InfoFilled,
  Document,
  Connection,
  Collection,
} from '@element-plus/icons-vue';
import * as m1Api from '@/api/m1';

interface Props {
  template: DeviceTemplate | null;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  edit: [template: DeviceTemplate];
  updated: [];
}>();

const hasMetadata = computed(() => {
  if (!props.template) return false;
  const metadata = props.template.metadata || [];
  return metadata.length > 0;
});

const metadataTableData = computed(() => {
  if (!props.template || !hasMetadata.value) return [];
  const metadata = props.template.metadata || [];
  return metadata.map((item) => ({ key: item.key, value: item.value }));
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
  if (props.template) {
    emit('edit', props.template);
  }
};

// ---------- 编辑元数据（模板为 key-value 数组） ----------
const showEditMetadataDialog = ref(false);
const editMetadataList = ref<Array<{ key: string; value: string }>>([]);
const savingMetadata = ref(false);

const openEditMetadata = () => {
  showEditMetadataDialog.value = true;
};

const fillEditMetadata = () => {
  const meta = props.template?.metadata || [];
  editMetadataList.value = meta.map((item) => ({ key: item.key, value: item.value }));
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
  if (!props.template?.id) return;
  const metadata = editMetadataList.value
    .filter((row) => row.key != null && String(row.key).trim() !== '')
    .map((row) => ({ key: String(row.key).trim(), value: row.value != null ? String(row.value) : '' }));
  savingMetadata.value = true;
  try {
    await m1Api.updateTemplate(props.template.id, { metadata });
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
  editIotList.value = props.template?.iotData ? [...props.template.iotData] : [];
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
  if (!props.template?.id) return;
  savingIot.value = true;
  try {
    await m1Api.updateTemplate(props.template.id, { iotData: editIotList.value });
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
  editKbTagsList.value = props.template?.kbTags ? [...props.template.kbTags] : [];
};

const saveEditKbTags = async () => {
  if (!props.template?.id) return;
  savingKbTags.value = true;
  try {
    await m1Api.updateTemplate(props.template.id, { kbTags: editKbTagsList.value });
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

.template-info-container {
  background: #ffffff;
  border-radius: 12px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
  overflow: hidden;
  height: 100%;
  display: flex;
  flex-direction: column;
}

.list-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  padding: 24px 32px;
  border-bottom: 1px solid $--border-color;
}

.header-left {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.list-title {
  font-size: 20px;
  font-weight: 600;
  color: #0f172a;
  margin: 0;
  line-height: 1.2;
}

.list-subtitle {
  font-size: 14px;
  color: #64748b;
  margin: 0;
  line-height: 1.4;
}

.list-content {
  flex: 1;
  overflow-y: auto;
  padding: 24px 32px;
}

.info-section {
  margin-bottom: 32px;

  &:last-child {
    margin-bottom: 0;
  }
}

.section-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 600;
  color: #0f172a;
  margin: 0 0 16px 0;
  padding-bottom: 12px;
  border-bottom: 2px solid $--border-color;

  .section-edit-btn {
    margin-left: auto;
  }
}

.edit-toolbar {
  margin-bottom: 4px;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 16px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 4px;

  &.full-width {
    grid-column: 1 / -1;
  }
}

.info-label {
  font-size: 12px;
  font-weight: 500;
  color: #64748b;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.info-value {
  font-size: 14px;
  color: #0f172a;
  word-break: break-word;

  &.code {
    font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
    font-size: 12px;
    background: #f1f5f9;
    padding: 4px 8px;
    border-radius: 4px;
    display: inline-block;
  }
}

.tags-container {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.mapping-cell {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.mapping-topic {
  font-family: 'SF Mono', 'Monaco', monospace;
  font-size: 12px;
  color: #64748b;
  background: #f1f5f9;
  padding: 2px 6px;
  border-radius: 3px;
}

.mapping-path {
  font-size: 12px;
  color: #94a3b8;
}

.empty-state {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 60px 32px;
}

// 表格优化：表头与描述列对齐
:deep(.el-table) {
  .el-table__header th {
    text-align: left;
  }
  .desc-cell .cell {
    display: block;
    text-align: left;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}
</style>

