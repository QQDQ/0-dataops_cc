# Dialog 弹出框使用指南

## 概述

本项目中的 Dialog 组件使用 Element Plus 的 `el-dialog`，并通过 `base-dialog` CSS 类来统一样式。

**注意**：我们不封装独立的 Dialog 组件，而是直接使用 Element Plus 的 `el-dialog` + 样式类的方式。

## 样式说明

### base-dialog 类

在 `src/styles/common.scss` 中已定义，包含：

- 统一的圆角：8px
- Header 样式：
  - 内边距：16px 24px
  - 底部边框分隔
  - 标题字体：16px、粗体
  - 关闭按钮：20px
- Body 样式：
  - 内边距：24px
- Footer 样式：
  - 顶部无额外内边距

### base-dialog-footer 类

用于包裹 footer 中的按钮，提供：
- Flex 布局
- 右对齐
- 按钮间距：16px

## 基本用法

### 1. 简单示例

```vue
<template>
  <el-dialog
    v-model="dialogVisible"
    class="base-dialog"
    title="标题"
    :width="640"
  >
    <!-- 内容 -->
    <div>这里是内容</div>

    <!-- Footer -->
    <template #footer>
      <span class="base-dialog-footer">
        <el-button size="small" @click="dialogVisible = false">
          取消
        </el-button>
        <el-button type="primary" size="small" @click="handleSubmit">
          确定
        </el-button>
      </span>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref } from 'vue';

const dialogVisible = ref(false);

const handleSubmit = () => {
  // 处理提交
  dialogVisible.value = false;
};
</script>
```

### 2. 带表单的弹出框

```vue
<template>
  <el-dialog
    v-model="dialogVisible"
    class="base-dialog"
    title="新增配置"
    :width="640"
  >
    <el-form :model="form" label-position="top">
      <el-form-item label="名称" required>
        <el-input v-model="form.name" />
      </el-form-item>
      <el-form-item label="描述">
        <el-input v-model="form.description" type="textarea" :rows="3" />
      </el-form-item>
    </el-form>

    <template #footer>
      <span class="base-dialog-footer">
        <el-button size="small" @click="cancel" :disabled="isSubmitting">
          取消
        </el-button>
        <el-button type="primary" size="small" @click="submit" :loading="isSubmitting">
          提交
        </el-button>
      </span>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref } from 'vue';

const dialogVisible = ref(false);
const isSubmitting = ref(false);
const form = ref({
  name: '',
  description: '',
});

const cancel = () => {
  dialogVisible.value = false;
};

const submit = async () => {
  isSubmitting.value = true;
  try {
    // 提交逻辑
    await api.submit(form.value);
    dialogVisible.value = false;
  } finally {
    isSubmitting.value = false;
  }
};
</script>
```

### 3. 可复用的 Dialog 组件

```vue
<!-- components/MyDialog.vue -->
<template>
  <el-dialog
    v-model="visible"
    class="base-dialog"
    :title="title"
    :width="width"
  >
    <slot></slot>

    <template #footer>
      <span class="base-dialog-footer">
        <el-button size="small" @click="handleCancel" :disabled="loading">
          {{ cancelText }}
        </el-button>
        <el-button type="primary" size="small" @click="handleConfirm" :loading="loading">
          {{ confirmText }}
        </el-button>
      </span>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';

interface Props {
  modelValue: boolean;
  title: string;
  width?: number | string;
  loading?: boolean;
  cancelText?: string;
  confirmText?: string;
}

const props = withDefaults(defineProps<Props>(), {
  width: 640,
  loading: false,
  cancelText: '取消',
  confirmText: '确定',
});

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void;
  (e: 'cancel'): void;
  (e: 'confirm'): void;
}>();

const visible = ref(props.modelValue);

watch(() => props.modelValue, (val) => {
  visible.value = val;
});

watch(visible, (val) => {
  emit('update:modelValue', val);
});

const handleCancel = () => {
  emit('cancel');
  visible.value = false;
};

const handleConfirm = () => {
  emit('confirm');
};
</script>
```

## 样式定制

如果需要调整特定 Dialog 的样式，可以：

### 1. 添加自定义类

```vue
<el-dialog
  v-model="dialogVisible"
  class="base-dialog my-custom-dialog"
  title="自定义Dialog"
>
  <!-- 内容 -->
</el-dialog>

<style scoped>
.my-custom-dialog {
  :deep(.el-dialog__body) {
    padding: 40px;
  }
}
</style>
```

### 2. 调整宽度

```vue
<!-- 使用数字（像素） -->
<el-dialog class="base-dialog" :width="800">

<!-- 使用百分比 -->
<el-dialog class="base-dialog" width="80%">

<!-- 使用字符串 -->
<el-dialog class="base-dialog" width="800px">
```

### 3. 添加 z-index

当有多层 Dialog 时：

```vue
<el-dialog
  class="base-dialog"
  :z-index="2000"
>
```

## 最佳实践

### ✅ 推荐做法

1. **总是添加 `base-dialog` 类**
   ```vue
   <el-dialog class="base-dialog" ...>
   ```

2. **Footer 按钮使用 `base-dialog-footer` 包裹**
   ```vue
   <template #footer>
     <span class="base-dialog-footer">
       <el-button size="small">取消</el-button>
       <el-button type="primary" size="small">确定</el-button>
     </span>
   </template>
   ```

3. **按钮统一使用 `size="small"`**
   ```vue
   <el-button size="small">按钮</el-button>
   ```

4. **加载状态使用 `:loading` 和 `:disabled`**
   ```vue
   <el-button
     :loading="isSubmitting"
     :disabled="isSubmitting"
   >
     提交
   </el-button>
   ```

5. **表单使用 `label-position="top"`**
   ```vue
   <el-form label-position="top">
   ```

### ❌ 避免做法

1. **不要忘记添加 `base-dialog` 类**
   ```vue
   <!-- ❌ 错误 -->
   <el-dialog title="标题">
   
   <!-- ✅ 正确 -->
   <el-dialog class="base-dialog" title="标题">
   ```

2. **不要使用内联样式调整基础样式**
   ```vue
   <!-- ❌ 错误 -->
   <el-dialog style="border-radius: 10px;">
   
   <!-- ✅ 正确：添加自定义类 -->
   <el-dialog class="base-dialog my-dialog">
   ```

3. **避免在 footer 中直接放按钮**
   ```vue
   <!-- ❌ 错误 -->
   <template #footer>
     <el-button>取消</el-button>
     <el-button>确定</el-button>
   </template>
   
   <!-- ✅ 正确 -->
   <template #footer>
     <span class="base-dialog-footer">
       <el-button>取消</el-button>
       <el-button>确定</el-button>
     </span>
   </template>
   ```

## 常见场景

### 1. 确认对话框

```vue
<el-dialog
  class="base-dialog"
  title="确认删除"
  :width="400"
>
  <p>确定要删除这条记录吗？此操作不可恢复。</p>
  
  <template #footer>
    <span class="base-dialog-footer">
      <el-button size="small" @click="dialogVisible = false">
        取消
      </el-button>
      <el-button type="danger" size="small" @click="handleDelete">
        删除
      </el-button>
    </span>
  </template>
</el-dialog>
```

### 2. 加载中状态

```vue
<el-dialog
  class="base-dialog"
  title="处理中"
  :close-on-click-modal="false"
  :close-on-press-escape="false"
  :show-close="false"
>
  <div v-loading="true" style="min-height: 100px;">
    正在处理，请稍候...
  </div>
</el-dialog>
```

### 3. 全屏 Dialog

```vue
<el-dialog
  class="base-dialog"
  title="详情"
  fullscreen
>
  <!-- 内容 -->
</el-dialog>
```

## 参考

- Element Plus Dialog 文档: https://element-plus.org/zh-CN/component/dialog.html
- 项目样式定义: `src/styles/common.scss`

