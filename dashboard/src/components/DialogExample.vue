<template>
  <el-dialog
    v-model="dialogVisible"
    class="base-dialog"
    title="示例弹出框"
    :width="640"
  >
    <!-- Dialog Body -->
    <el-form :model="form" label-position="top">
      <el-form-item label="名称" required>
        <el-input v-model="form.name" placeholder="请输入名称" />
      </el-form-item>
      <el-form-item label="描述">
        <el-input
          v-model="form.description"
          type="textarea"
          :rows="3"
          placeholder="请输入描述"
        />
      </el-form-item>
      <el-form-item label="启用">
        <el-switch v-model="form.enabled" />
      </el-form-item>
    </el-form>

    <!-- Dialog Footer -->
    <template #footer>
      <span class="base-dialog-footer">
        <el-button size="small" @click="dialogVisible = false">
          取消
        </el-button>
        <el-button type="primary" size="small" @click="handleSubmit">
          提交
        </el-button>
      </span>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref } from 'vue';

// Dialog 显示状态
const dialogVisible = ref(false);

// 表单数据
const form = ref({
  name: '',
  description: '',
  enabled: false,
});

// 提交处理
const handleSubmit = () => {
  console.log('提交表单：', form.value);
  dialogVisible.value = false;
};

// 暴露打开方法供父组件调用
defineExpose({
  open: () => {
    dialogVisible.value = true;
  },
});
</script>

<style lang="scss" scoped>
// base-dialog 类的样式已在 common.scss 中定义
// 这里可以添加组件特定的样式

.base-dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 16px;
}
</style>

