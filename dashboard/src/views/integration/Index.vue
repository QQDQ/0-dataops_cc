<template>
  <div class="page-container">
    <div class="page-placeholder">
      <el-icon :size="64" class="placeholder-icon"><Connection /></el-icon>
      <h2>集成页面</h2>
      <p class="placeholder-desc">即将推出：第三方系统与数据源接入配置</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Connection } from '@element-plus/icons-vue';
</script>

<style lang="scss" scoped>
@import '@/styles/neuronex-variables.scss';

.page-container {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.page-placeholder {
  text-align: center;
  max-width: 360px;

  .placeholder-icon {
    color: $--text-color-thirdary;
  }

  h2 {
    margin: 20px 0 10px;
    color: $--page-title-color;
  }

  .placeholder-desc {
    color: $--text-color-thirdary;
    font-size: 14px;
    line-height: 1.5;
  }
}
</style>

