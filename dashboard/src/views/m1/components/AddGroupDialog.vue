<template>
  <el-dialog
    v-model="dialogVisible"
    class="base-dialog"
    :title="isEdit ? '编辑组节点' : '添加组节点'"
    :width="720"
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
          placeholder="请输入组节点名称"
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

      <el-form-item label="UUID">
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
            :disabled="metadataList.length >= 5"
          >
            添加元数据 ({{ metadataList.length }}/5)
          </el-button>

          <el-table
            :data="metadataList"
            style="margin-top: 16px"
            border
            size="small"
          >
            <el-table-column label="Key" width="200">
              <template #default="{ row, $index }">
                <el-input
                  v-model="row.key"
                  size="small"
                  @change="handleMetadataKeyChange($index, row.oldKey, row.key)"
                />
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
    </el-form>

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
import { ref, reactive, watch, computed } from 'vue';
import type { GroupNode } from '@/types/m1';
import { Plus, Delete } from '@element-plus/icons-vue';
import { ElMessage, type FormInstance, type FormRules } from 'element-plus';

interface Props {
  modelValue: boolean;
  node?: GroupNode | null;
  parentId?: string;
}

const props = withDefaults(defineProps<Props>(), {
  node: null,
  parentId: undefined,
});

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void;
  (e: 'submit', node: GroupNode, parentId?: string): void;
}>();

const dialogVisible = computed({
  get: () => props.modelValue,
  set: (val) => emit('update:modelValue', val),
});

const isEdit = computed(() => !!props.node && !(props.node as any)._isNew);

const formRef = ref<FormInstance>();
const isSubmitting = ref(false);

const form = reactive({
  id: '',
  name: '',
  alias: '',
  description: '',
  metadata: {} as Record<string, string>,
});

interface MetadataRow {
  key: string;
  value: string;
  oldKey?: string;
}

const metadataList = ref<MetadataRow[]>([]);

const formRules: FormRules = {
  name: [
    { required: true, message: '请输入组节点名称', trigger: 'blur' },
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
};

// 初始化表单
const initForm = () => {
  if (props.node) {
    form.id = props.node.id;
    form.name = props.node.name || '';
    form.alias = props.node.alias || '';
    form.description = props.node.description || '';
    form.metadata = { ...(props.node.metadata || {}) };
    metadataList.value = Object.entries(form.metadata).map(([key, value]) => ({
      key,
      value,
      oldKey: key,
    }));
  } else {
    form.id = '';
    form.name = '';
    form.alias = '';
    form.description = '';
    form.metadata = {};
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

const handleAddMetadata = () => {
  if (metadataList.value.length >= 5) {
    ElMessage.warning('最多只能添加 5 个元数据');
    return;
  }
  metadataList.value.push({ key: '', value: '', oldKey: '' });
};

const handleMetadataKeyChange = (index: number, _oldKey: string, newKey: string) => {
  metadataList.value[index].oldKey = newKey;
};

const handleDeleteMetadata = (index: number) => {
  metadataList.value.splice(index, 1);
};

const handleClose = () => {
  dialogVisible.value = false;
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
  const newMetadata: Record<string, string> = {};
  metadataList.value.forEach((row) => {
    if (row.key && row.key.trim() && row.value && row.value.trim()) {
      newMetadata[row.key.trim()] = row.value.trim();
    }
  });
  form.metadata = newMetadata;

  isSubmitting.value = true;
  try {
    const nodeData: GroupNode = {
      id: form.id || (props.node?.id || ''),
      type: 'group',
      name: form.name,
      alias: form.alias,
      description: form.description,
      metadata: form.metadata,
      children: props.node?.children || [],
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
.metadata-section {
  width: 100%;
}
</style>

