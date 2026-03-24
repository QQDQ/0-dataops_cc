<template>
  <el-dialog
    v-model="dialogVisible"
    class="base-dialog"
    :title="isEdit ? '编辑模板' : '添加模板'"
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
          placeholder="请输入模板名称"
          maxlength="50"
          show-word-limit
        />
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
                <el-input
                  v-model="row.value"
                  size="small"
                />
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
            @click="showAddIotDialog = true"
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
            <el-table-column label="名称" prop="name" width="150" />
            <el-table-column label="类型" width="120">
              <template #default="{ row }">
                {{ getIotTypeText(row.type) }}
              </template>
            </el-table-column>
            <el-table-column label="数据类型" prop="dataType" width="120" />
            <el-table-column label="映射详情" prop="mapping" show-overflow-tooltip />
            <el-table-column label="描述" prop="description" show-overflow-tooltip />
            <el-table-column label="操作" width="100" align="center">
              <template #default="{ $index }">
                <el-button
                  type="danger"
                  :icon="Delete"
                  size="small"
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
    </el-form>

    <!-- 添加 IoT 数据对话框 -->
    <el-dialog
      v-model="showAddIotDialog"
      class="base-dialog"
      title="添加 IoT 数据"
      width="600"
      append-to-body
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
              placeholder="例如: factory/${Area_Name}/${Device_Name}/temp"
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
          <el-button size="small" @click="showAddIotDialog = false">取消</el-button>
          <el-button type="primary" size="small" @click="handleAddIotData">添加</el-button>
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
import type { DeviceTemplate, IotDataPoint, TemplateMetadata } from '@/types/m1';
import { Plus, Delete } from '@element-plus/icons-vue';
import { ElMessage, type FormInstance, type FormRules } from 'element-plus';

interface Props {
  modelValue: boolean;
  template?: DeviceTemplate | null;
}

const props = withDefaults(defineProps<Props>(), {
  template: null,
});

const emit = defineEmits<{
  'update:modelValue': [value: boolean];
  submit: [template: DeviceTemplate];
}>();

const dialogVisible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
});

const isEdit = computed(() => !!props.template && !(props.template as any)._isNew);

const formRef = ref<FormInstance>();
const isSubmitting = ref(false);
const showAddIotDialog = ref(false);
const tagInputVisible = ref(false);
const tagInputValue = ref('');
const tagInputRef = ref();

const form = reactive({
  id: '',
  name: '',
  description: '',
  metadata: [] as TemplateMetadata[],
  iotData: [] as IotDataPoint[],
  kbTags: [] as string[],
});

const metadataList = ref<TemplateMetadata[]>([]);

const formRules: FormRules = {
  name: [
    { required: true, message: '请输入模板名称', trigger: 'blur' },
    { min: 1, max: 50, message: '长度在 1 到 50 个字符', trigger: 'blur' },
  ],
};

const measurementPoints = computed(() =>
  form.iotData.filter((d) => d.type === 'measurement')
);

const iotForm = reactive({
  type: 'measurement' as 'measurement' | 'computed-formula' | 'computed-window',
  name: '',
  dataType: 'Double',
  mapping: '',
  jsonPath: '',
  sourcePoint: '',
  aggFunc: 'AVG',
  window: '',
});

// 初始化表单
const initForm = () => {
  if (props.template) {
    form.id = props.template.id;
    form.name = props.template.name || '';
    form.description = props.template.description || '';
    form.metadata = [...(props.template.metadata || [])];
    form.iotData = [...(props.template.iotData || [])];
    form.kbTags = [...(props.template.kbTags || [])];
    metadataList.value = [...form.metadata];
  } else {
    form.id = '';
    form.name = '';
    form.description = '';
    form.metadata = [];
    form.iotData = [];
    form.kbTags = [];
    metadataList.value = [];
  }
};

watch(
  () => [props.modelValue, props.template],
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

const handleAddIotData = () => {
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

  const newPoint: IotDataPoint = {
    name: iotForm.name.trim(),
    type: iotForm.type,
    dataType: iotForm.type === 'measurement' ? iotForm.dataType : 'Double',
    mapping: mapping.trim(),
    ...(iotForm.jsonPath && iotForm.jsonPath.trim() && { jsonPath: iotForm.jsonPath.trim() }),
    ...(iotForm.description && iotForm.description.trim() && { description: iotForm.description.trim() }),
  };

  form.iotData.push(newPoint);
  showAddIotDialog.value = false;

  // 重置表单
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
  form.metadata = metadataList.value
    .filter((row) => row.key && row.key.trim() && row.value && row.value.trim())
    .map((row) => ({
      key: row.key.trim(),
      value: row.value.trim(),
    }));

  isSubmitting.value = true;
  try {
    const templateData: DeviceTemplate = {
      id: form.id || (props.template?.id || ''),
      name: form.name,
      description: form.description,
      params: [], // 不再使用模板参数
      metadata: form.metadata,
      iotData: [...form.iotData],
      kbTags: form.kbTags.length > 0 ? [...form.kbTags] : undefined,
    };

    // 如果是新模板，添加标记
    if (!isEdit.value) {
      (templateData as any)._isNew = true;
    }

    emit('submit', templateData);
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
</style>

