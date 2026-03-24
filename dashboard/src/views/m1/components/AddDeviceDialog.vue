<template>
  <el-dialog
    v-model="dialogVisible"
    class="base-dialog"
    :title="isEdit ? '编辑设备节点' : '添加设备节点'"
    :width="800"
    @close="handleClose"
  >
    <el-form
      :model="form"
      :rules="formRules"
      ref="formRef"
      label-position="top"
    >
      <el-form-item label="名称" prop="name" required>
        <el-input
          v-model="form.name"
          placeholder="请输入设备名称"
          maxlength="64"
          show-word-limit
        />
        <div class="form-item-tip">名称用于生成 MQTT Topic，只能包含字母、数字、下划线和短横线</div>
      </el-form-item>

      <el-form-item label="别名" prop="alias">
        <el-input
          v-model="form.alias"
          placeholder="请输入别名（支持中文）"
          maxlength="64"
          show-word-limit
        />
        <div class="form-item-tip">别名用于显示，支持中文</div>
      </el-form-item>

      <el-form-item label="ID">
        <el-input v-model="form.id" disabled />
      </el-form-item>

      <el-form-item label="描述">
        <el-input
          v-model="form.description"
          type="textarea"
          :rows="3"
          placeholder="请输入描述信息"
          maxlength="200"
          show-word-limit
        />
      </el-form-item>

      <!-- MQTT 发布配置 -->
      <el-divider content-position="left">MQTT 发布配置</el-divider>
      
      <el-form-item label="启用发布">
        <el-switch v-model="form.mqttPublishEnabled" />
        <span class="switch-label">{{ form.mqttPublishEnabled ? '开启' : '关闭' }}</span>
      </el-form-item>
      
      <el-form-item label="发布间隔" v-if="form.mqttPublishEnabled">
        <el-input-number
          v-model="form.mqttPublishInterval"
          :min="1"
          :max="3600"
          :step="1"
          style="width: 200px"
        />
        <span class="unit-label">秒</span>
        <div class="form-item-tip">设备数据 MQTT 发布的时间间隔（1-3600 秒）</div>
      </el-form-item>

      <el-divider content-position="left">设备来源</el-divider>

      <el-form-item label="来源" prop="source" required>
        <el-radio-group v-model="form.source" @change="handleSourceChange">
          <el-radio label="direct">直接创建</el-radio>
          <el-radio label="template">模板选择</el-radio>
        </el-radio-group>
      </el-form-item>

      <el-form-item
        v-if="form.source === 'template'"
        label="模板"
        prop="templateId"
        required
      >
        <el-select
          v-model="form.templateId"
          placeholder="请选择模板"
          style="width: 100%"
          @change="handleTemplateChange"
        >
          <el-option
            v-for="template in props.templates"
            :key="template.id"
            :label="template.name"
            :value="template.id"
          />
        </el-select>
      </el-form-item>

      <!-- 直接创建模式 -->
      <template v-if="form.source === 'direct'">
        <el-form-item label="元数据">
          <div class="metadata-section">
            <el-button
              :icon="Plus"
              size="small"
              @click="handleAddMetadata"
            >
              添加元数据
            </el-button>

            <el-table
              :data="metadataList"
              style="margin-top: 16px"
              border
              size="small"
            >
              <el-table-column label="Key" width="150">
                <template #default="{ row }">
                  <el-input v-model="row.key" size="small" />
                </template>
              </el-table-column>

              <el-table-column label="Value">
                <template #default="{ row }">
                  <el-input v-model="row.value" size="small" />
                </template>
              </el-table-column>

              <el-table-column label="操作" width="100" align="center">
                <template #default="{ $index }">
                  <el-button
                    type="danger"
                    :icon="Delete"
                    size="small"
                    @click="handleDeleteMetadata($index)"
                  />
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-form-item>

        <el-form-item label="IoT 数据">
          <div class="iot-data-section">
            <el-button
              :icon="Plus"
              size="small"
              @click="handleOpenIotDialog()"
            >
              添加 IoT 数据
            </el-button>

            <el-table
              :data="form.iotData"
              style="margin-top: 16px"
              border
              size="small"
              v-if="form.iotData.length > 0"
            >
              <el-table-column label="名称" prop="name" width="120" />
              <el-table-column label="类型" width="100">
                <template #default="{ row }">
                  {{ getIotTypeText(row.type) }}
                </template>
              </el-table-column>
              <el-table-column label="数据类型" prop="dataType" width="80" />
              <el-table-column label="映射详情" show-overflow-tooltip>
                <template #default="{ row }">
                  <div class="mapping-cell">
                    <span>{{ row.mapping }}</span>
                    <span v-if="row.jsonPath" class="json-path">
                      → {{ row.jsonPath }}
                    </span>
                  </div>
                </template>
              </el-table-column>
              <el-table-column label="描述" prop="description" width="100" show-overflow-tooltip />
              <el-table-column label="操作" width="100" align="center">
                <template #default="{ row, $index }">
                  <el-button
                    type="primary"
                    :icon="Edit"
                    size="small"
                    link
                    @click="handleEditIotData($index, row)"
                  />
                  <el-button
                    type="danger"
                    :icon="Delete"
                    size="small"
                    link
                    @click="handleDeleteIotData($index)"
                  />
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-form-item>

        <el-form-item label="知识库关联">
          <div class="kb-tags-section">
            <el-tag
              v-for="tag in form.kbTags"
              :key="tag"
              closable
              style="margin-right: 8px; margin-bottom: 8px"
              @close="handleRemoveTag(tag)"
            >
              {{ tag }}
            </el-tag>

            <el-input
              v-if="tagInputVisible"
              ref="tagInputRef"
              v-model="tagInputValue"
              size="small"
              style="width: 120px"
              @keyup.enter="handleAddTag"
              @blur="handleAddTag"
            />

            <el-button
              v-else
              size="small"
              :icon="Plus"
              @click="showTagInput"
            >
              添加标签
            </el-button>
          </div>
        </el-form-item>
      </template>

      <!-- 模板选择模式 - 只有选择了模板后才显示 -->
      <template v-if="form.source === 'template' && form.templateId">
        <el-form-item label="元数据">
          <div class="metadata-section">
            <el-button
              :icon="Plus"
              size="small"
              @click="handleAddMetadata"
            >
              添加元数据
            </el-button>

            <el-table
              :data="metadataList"
              style="margin-top: 16px"
              border
              size="small"
            >
              <el-table-column label="Key" width="150">
                <template #default="{ row }">
                  <el-input v-model="row.key" size="small" />
                </template>
              </el-table-column>

              <el-table-column label="Value">
                <template #default="{ row }">
                  <el-input v-model="row.value" size="small" />
                </template>
              </el-table-column>

              <el-table-column label="操作" width="100" align="center">
                <template #default="{ $index }">
                  <el-button
                    type="danger"
                    :icon="Delete"
                    size="small"
                    @click="handleDeleteMetadata($index)"
                  />
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-form-item>

        <el-form-item label="IoT 数据">
          <div class="iot-data-section">
            <el-button
              :icon="Plus"
              size="small"
              @click="handleOpenIotDialog()"
            >
              添加 IoT 数据
            </el-button>

            <el-table
              :data="form.iotData"
              style="margin-top: 16px"
              border
              size="small"
              v-if="form.iotData.length > 0"
            >
              <el-table-column label="名称" prop="name" width="120" />
              <el-table-column label="类型" width="100">
                <template #default="{ row }">
                  {{ getIotTypeText(row.type) }}
                </template>
              </el-table-column>
              <el-table-column label="数据类型" prop="dataType" width="80" />
              <el-table-column label="映射详情" show-overflow-tooltip>
                <template #default="{ row }">
                  <div class="mapping-cell">
                    <span>{{ row.mapping }}</span>
                    <span v-if="row.jsonPath" class="json-path">
                      → {{ row.jsonPath }}
                    </span>
                  </div>
                </template>
              </el-table-column>
              <el-table-column label="描述" prop="description" width="100" show-overflow-tooltip />
              <el-table-column label="操作" width="100" align="center">
                <template #default="{ row, $index }">
                  <el-button
                    type="primary"
                    :icon="Edit"
                    size="small"
                    link
                    @click="handleEditIotData($index, row)"
                  />
                  <el-button
                    type="danger"
                    :icon="Delete"
                    size="small"
                    link
                    @click="handleDeleteIotData($index)"
                  />
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-form-item>

        <el-form-item label="知识库关联">
          <div class="kb-tags-section">
            <el-tag
              v-for="tag in form.kbTags"
              :key="tag"
              closable
              style="margin-right: 8px; margin-bottom: 8px"
              @close="handleRemoveTag(tag)"
            >
              {{ tag }}
            </el-tag>

            <el-input
              v-if="tagInputVisible"
              ref="tagInputRef"
              v-model="tagInputValue"
              size="small"
              style="width: 120px"
              @keyup.enter="handleAddTag"
              @blur="handleAddTag"
            />

            <el-button
              v-else
              size="small"
              :icon="Plus"
              @click="showTagInput"
            >
              添加标签
            </el-button>
          </div>
        </el-form-item>
      </template>
    </el-form>

    <!-- 添加/编辑 IoT 数据对话框 -->
    <el-dialog
      v-model="showAddIotDialog"
      class="base-dialog"
      :title="editingIotIndex !== null ? '编辑 IoT 数据' : '添加 IoT 数据'"
      width="600"
      append-to-body
      @close="handleCloseIotDialog"
    >
      <el-form :model="iotForm" label-width="120px" label-position="top">
        <el-form-item label="数据类型">
          <el-radio-group v-model="iotForm.type">
            <el-radio label="measurement">测量数据</el-radio>
            <el-radio label="computed-formula">计算-公式</el-radio>
            <el-radio label="computed-window">计算-时间窗口</el-radio>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="名称">
          <el-input v-model="iotForm.name" placeholder="例如: Temperature" />
        </el-form-item>

        <el-form-item label="描述">
          <el-input
            v-model="iotForm.description"
            type="textarea"
            :rows="2"
            placeholder="请输入描述信息（可选）"
            maxlength="200"
            show-word-limit
          />
        </el-form-item>

        <template v-if="iotForm.type === 'measurement'">
          <el-form-item label="数据类型">
            <el-select v-model="iotForm.dataType" style="width: 100%">
              <el-option label="Integer" value="Integer" />
              <el-option label="Double" value="Double" />
              <el-option label="Boolean" value="Boolean" />
              <el-option label="String" value="String" />
            </el-select>
          </el-form-item>

          <el-form-item label="MQTT Topic">
            <el-input
              v-model="iotForm.mapping"
              placeholder="例如: factory/z1/device-001/temp"
            />
          </el-form-item>

          <el-form-item label="JSON 路径">
            <el-input
              v-model="iotForm.jsonPath"
              placeholder="例如: value.temp (可选)"
            />
          </el-form-item>
        </template>

        <template v-else-if="iotForm.type === 'computed-formula'">
          <el-form-item label="计算公式">
            <el-input
              v-model="iotForm.mapping"
              placeholder="例如: ([Temperature] * 1.8) + 32"
            />
          </el-form-item>
        </template>

        <template v-else-if="iotForm.type === 'computed-window'">
          <el-form-item label="源数据点">
            <el-select v-model="iotForm.sourcePoint" style="width: 100%">
              <el-option
                v-for="point in measurementPoints"
                :key="point.name"
                :label="point.name"
                :value="point.name"
              />
            </el-select>
          </el-form-item>

          <el-form-item label="聚合函数">
            <el-select v-model="iotForm.aggFunc" style="width: 100%">
              <el-option label="AVG (平均值)" value="AVG" />
              <el-option label="MIN (最小值)" value="MIN" />
              <el-option label="MAX (最大值)" value="MAX" />
              <el-option label="SUM (求和)" value="SUM" />
              <el-option label="COUNT (计数)" value="COUNT" />
            </el-select>
          </el-form-item>

          <el-form-item label="时间窗口">
            <el-input v-model="iotForm.window" placeholder="例如: 5m, 1h, 1d" />
          </el-form-item>
        </template>
      </el-form>

      <template #footer>
        <span class="base-dialog-footer">
          <el-button size="small" @click="handleCloseIotDialog">取消</el-button>
          <el-button type="primary" size="small" @click="handleSaveIotData">
            {{ editingIotIndex !== null ? '保存' : '添加' }}
          </el-button>
        </span>
      </template>
    </el-dialog>

    <template #footer>
      <span class="base-dialog-footer">
        <el-button size="small" @click="handleClose" :disabled="isSubmitting">
          取消
        </el-button>
        <el-button
          type="primary"
          size="small"
          @click="handleSubmit"
          :loading="isSubmitting"
        >
          {{ isEdit ? '保存' : '创建' }}
        </el-button>
      </span>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, reactive, watch, computed, nextTick } from 'vue';
import type { DeviceNode, DeviceTemplate, IotDataPoint } from '@/types/m1';
import { Plus, Delete, Edit } from '@element-plus/icons-vue';
import { ElMessage, type FormInstance, type FormRules } from 'element-plus';

interface Props {
  modelValue: boolean;
  node?: DeviceNode | null;
  parentId?: string;
  templates?: DeviceTemplate[];
}

const props = withDefaults(defineProps<Props>(), {
  node: null,
  parentId: undefined,
  templates: () => [],
});

const emit = defineEmits<{
  'update:modelValue': [value: boolean];
  submit: [node: DeviceNode, parentId?: string];
}>();

const dialogVisible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
});

const isEdit = computed(() => !!props.node && !(props.node as any)._isNew);

const formRef = ref<FormInstance>();
const isSubmitting = ref(false);
const showAddIotDialog = ref(false);
const editingIotIndex = ref<number | null>(null); // 正在编辑的点位索引
const tagInputVisible = ref(false);
const tagInputValue = ref('');
const tagInputRef = ref();

const form = reactive({
  id: '',
  name: '',
  alias: '',
  description: '',
  mqttPublishEnabled: true,
  mqttPublishInterval: 10,
  source: 'direct' as 'direct' | 'template',
  templateId: '',
  metadata: {} as Record<string, string>,
  iotData: [] as IotDataPoint[],
  kbTags: [] as string[],
});

const metadataList = ref<Array<{ key: string; value: string }>>([]);

const formRules: FormRules = {
  name: [
    { required: true, message: '请输入设备名称', trigger: 'blur' },
    { min: 1, max: 64, message: '长度在 1 到 64 个字符', trigger: 'blur' },
    {
      pattern: /^[a-zA-Z0-9_-]+$/,
      message: '名称只能包含字母、数字、下划线和短横线（符合 MQTT Topic 规范）',
      trigger: 'blur',
    },
  ],
  alias: [
    { max: 64, message: '长度不能超过 64 个字符', trigger: 'blur' },
    {
      pattern: /^[a-zA-Z0-9_\-\u4E00-\u9FFF]*$/,
      message: '别名只能包含字母、数字、下划线、短横线和中文',
      trigger: 'blur',
    },
  ],
  source: [
    { required: true, message: '请选择来源', trigger: 'change' },
  ],
  templateId: [
    {
      validator: (rule: any, value: any, callback: any) => {
        if (form.source === 'template' && !value) {
          callback(new Error('请选择模板'));
        } else {
          callback();
        }
      },
      trigger: 'change',
    },
  ],
};

const measurementPoints = computed(() =>
  form.iotData.filter((d) => d.type === 'measurement')
);

const iotForm = reactive({
  type: 'measurement' as 'measurement' | 'computed-formula' | 'computed-window',
  name: '',
  description: '',
  dataType: 'Double',
  mapping: '',
  jsonPath: '',
  sourcePoint: '',
  aggFunc: 'AVG',
  window: '',
});

// 加载模板数据
const loadTemplateData = (templateId: string) => {
  const template = props.templates?.find((t) => t.id === templateId);
  if (!template) return;

  // 加载元数据
  const templateMetadata: Record<string, string> = {};
  template.metadata.forEach((item) => {
    templateMetadata[item.key] = item.value;
  });
  form.metadata = { ...templateMetadata };
  metadataList.value = Object.entries(form.metadata).map(([key, value]) => ({
    key,
    value,
  }));

  // 加载 IoT 数据
  form.iotData = [...template.iotData];

  // 加载知识库标签
  form.kbTags = [...(template.kbTags || [])];
};

// 处理来源变化
const handleSourceChange = (value: string) => {
  if (value === 'direct') {
    // 切换到直接创建，清空模板相关数据
    form.templateId = '';
    form.metadata = {};
    form.iotData = [];
    form.kbTags = [];
    metadataList.value = [];
  } else {
    // 切换到模板选择，如果已有模板ID，加载数据
    if (form.templateId) {
      loadTemplateData(form.templateId);
    }
  }
};

// 处理模板选择变化
const handleTemplateChange = (templateId: string) => {
  if (templateId) {
    loadTemplateData(templateId);
  } else {
    // 清空模板数据
    form.metadata = {};
    form.iotData = [];
    form.kbTags = [];
    metadataList.value = [];
  }
};

// 初始化表单
const initForm = () => {
  if (props.node) {
    form.id = props.node.id;
    form.name = props.node.name || '';
    form.alias = props.node.alias || '';
    form.description = props.node.description || '';
    form.mqttPublishEnabled = props.node.mqttPublishEnabled ?? true;
    form.mqttPublishInterval = props.node.mqttPublishInterval ?? 10;
    form.source = props.node.source || 'direct';
    form.templateId = props.node.templateId || '';
    form.metadata = { ...(props.node.metadata || {}) };
    form.iotData = [...(props.node.iotData || [])];
    form.kbTags = [...(props.node.kbTags || [])];
    metadataList.value = Object.entries(form.metadata).map(([key, value]) => ({
      key,
      value,
    }));
  } else {
    form.id = '';
    form.name = '';
    form.alias = '';
    form.description = '';
    form.mqttPublishEnabled = true;
    form.mqttPublishInterval = 10;
    form.source = 'direct';
    form.templateId = '';
    form.metadata = {};
    form.iotData = [];
    form.kbTags = [];
    metadataList.value = [];
  }
};

watch(
  () => [props.modelValue, props.node],
  () => {
    if (props.modelValue) {
      initForm();
    }
  },
  { immediate: true }
);

const getIotTypeText = (type: string) => {
  const typeMap: Record<string, string> = {
    measurement: '测量数据',
    'computed-formula': '计算-公式',
    'computed-window': '计算-时间窗口',
  };
  return typeMap[type] || type;
};

const handleAddMetadata = () => {
  metadataList.value.push({ key: '', value: '' });
};

const handleDeleteMetadata = (index: number) => {
  metadataList.value.splice(index, 1);
};

// 重置 IoT 表单
const resetIotForm = () => {
  Object.assign(iotForm, {
    type: 'measurement',
    name: '',
    description: '',
    dataType: 'Double',
    mapping: '',
    jsonPath: '',
    sourcePoint: '',
    aggFunc: 'AVG',
    window: '',
  });
};

// 打开添加 IoT 对话框
const handleOpenIotDialog = () => {
  editingIotIndex.value = null;
  resetIotForm();
  showAddIotDialog.value = true;
};

// 打开编辑 IoT 对话框
const handleEditIotData = (index: number, row: IotDataPoint) => {
  editingIotIndex.value = index;
  
  // 填充表单
  iotForm.type = row.type;
  iotForm.name = row.name;
  iotForm.description = row.description || '';
  iotForm.dataType = row.dataType || 'Double';
  iotForm.jsonPath = row.jsonPath || '';
  
  // 根据类型解析 mapping
  if (row.type === 'measurement') {
    iotForm.mapping = row.mapping;
  } else if (row.type === 'computed-formula') {
    iotForm.mapping = row.mapping;
  } else if (row.type === 'computed-window') {
    // 解析 "AVG([Temperature], 5m)" 格式
    const match = row.mapping.match(/^(\w+)\(\[([^\]]+)\],\s*(.+)\)$/);
    if (match) {
      iotForm.aggFunc = match[1];
      iotForm.sourcePoint = match[2];
      iotForm.window = match[3];
    } else {
      iotForm.mapping = row.mapping;
    }
  }
  
  showAddIotDialog.value = true;
};

// 关闭 IoT 对话框
const handleCloseIotDialog = () => {
  showAddIotDialog.value = false;
  editingIotIndex.value = null;
  resetIotForm();
};

// 保存 IoT 数据（添加或编辑）
const handleSaveIotData = () => {
  // 验证名称
  if (!iotForm.name || !iotForm.name.trim()) {
    ElMessage.warning('请输入数据点名称');
    return;
  }

  let mapping = '';

  // 根据类型验证必填字段
  if (iotForm.type === 'measurement') {
    // 测量数据：名称、数据类型、mapping必填
    if (!iotForm.dataType) {
      ElMessage.warning('请选择数据类型');
      return;
    }
    if (!iotForm.mapping || !iotForm.mapping.trim()) {
      ElMessage.warning('请输入MQTT Topic');
      return;
    }
    mapping = iotForm.mapping;
  } else if (iotForm.type === 'computed-formula') {
    // 计算-公式：名称、计算公式必填
    if (!iotForm.mapping || !iotForm.mapping.trim()) {
      ElMessage.warning('请输入计算公式');
      return;
    }
    mapping = iotForm.mapping;
  } else if (iotForm.type === 'computed-window') {
    // 计算-时间窗口：名称、源数据点、聚合函数、时间窗口必填
    if (!iotForm.sourcePoint) {
      ElMessage.warning('请选择源数据点');
      return;
    }
    if (!iotForm.aggFunc) {
      ElMessage.warning('请选择聚合函数');
      return;
    }
    if (!iotForm.window || !iotForm.window.trim()) {
      ElMessage.warning('请输入时间窗口');
      return;
    }
    mapping = `${iotForm.aggFunc}([${iotForm.sourcePoint}], ${iotForm.window})`;
  }

  const pointData: IotDataPoint = {
    name: iotForm.name.trim(),
    type: iotForm.type,
    dataType: iotForm.type === 'measurement' ? iotForm.dataType : 'Double',
    mapping: mapping.trim(),
    ...(iotForm.jsonPath && iotForm.jsonPath.trim() && { jsonPath: iotForm.jsonPath.trim() }),
    ...(iotForm.description && iotForm.description.trim() && { description: iotForm.description.trim() }),
  };

  if (editingIotIndex.value !== null) {
    // 编辑模式：替换原有数据
    form.iotData[editingIotIndex.value] = pointData;
  } else {
    // 添加模式：追加数据
    form.iotData.push(pointData);
  }
  
  handleCloseIotDialog();
};

const handleDeleteIotData = (index: number) => {
  form.iotData.splice(index, 1);
};

const showTagInput = () => {
  tagInputVisible.value = true;
  nextTick(() => {
    tagInputRef.value?.focus();
  });
};

const handleAddTag = () => {
  if (tagInputValue.value) {
    form.kbTags.push(tagInputValue.value);
    tagInputValue.value = '';
  }
  tagInputVisible.value = false;
};

const handleRemoveTag = (tag: string) => {
  const index = form.kbTags.indexOf(tag);
  if (index > -1) {
    form.kbTags.splice(index, 1);
  }
};

const handleClose = () => {
  dialogVisible.value = false;
  showAddIotDialog.value = false;
  if (formRef.value) {
    formRef.value.resetFields();
  }
};

const handleSubmit = async () => {
  if (!formRef.value) return;

  // 如果选择了模板，验证模板ID
  if (form.source === 'template' && !form.templateId) {
    ElMessage.warning('请选择模板');
    return;
  }

  const valid = await formRef.value.validate().catch(() => false);
  if (!valid) {
    return;
  }

  // 验证元数据：所有行的key和value都必须填写
  const invalidMetadata = metadataList.value.find((row) => {
    const hasKey = row.key && row.key.trim();
    const hasValue = row.value && row.value.trim();
    // 如果key或value有一个为空，但另一个不为空，则无效
    // 如果两个都为空，则忽略（空行）
    return (hasKey && !hasValue) || (!hasKey && hasValue);
  });

  if (invalidMetadata) {
    ElMessage.warning('元数据中每行的Key和Value都必须填写完整');
    return;
  }

  // 同步元数据（只保留key和value都填写的行）
  const newMetadata: Record<string, string> = {};
  metadataList.value.forEach((row) => {
    if (row.key && row.key.trim() && row.value && row.value.trim()) {
      newMetadata[row.key.trim()] = row.value.trim();
    }
  });
  form.metadata = newMetadata;

  isSubmitting.value = true;
  try {
    const nodeData: DeviceNode = {
      id: form.id || (props.node?.id || ''),
      type: 'device',
      name: form.name,
      alias: form.alias,
      description: form.description,
      mqttPublishEnabled: form.mqttPublishEnabled,
      mqttPublishInterval: form.mqttPublishInterval,
      source: form.source,
      templateId: form.templateId || undefined,
      metadata: form.metadata,
      iotData: [...form.iotData],
      kbTags: [...form.kbTags],
    };

    // 如果是新节点，添加标记
    if (!isEdit.value) {
      (nodeData as any)._isNew = true;
    }

    emit('submit', nodeData, props.parentId);
    handleClose();
  } catch (error: any) {
    ElMessage.error('操作失败: ' + (error.message || '未知错误'));
  } finally {
    isSubmitting.value = false;
  }
};
</script>

<style lang="scss" scoped>
.metadata-section,
.iot-data-section,
.kb-tags-section {
  width: 100%;
}

.switch-label {
  margin-left: 8px;
  color: #606266;
}

.unit-label {
  margin-left: 8px;
  color: #606266;
}

.mapping-cell {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  
  .json-path {
    color: #909399;
    font-size: 12px;
  }
}
</style>

