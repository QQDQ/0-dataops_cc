<template>
  <div class="welcome-container">
    <div class="welcome-icon">🏭</div>
    <h1 class="welcome-title">M1 工业数据建模</h1>
    <p class="welcome-desc">
      统一命名空间 (UNS) 引擎 - 定义工业资产模型，建立数据映射规则，打通 OT 与 IT 数据边界
    </p>
    
    <div class="feature-grid">
      <div class="feature-card feature-card--lead">
        <div class="feature-icon">📦</div>
        <h3>资产建模</h3>
        <p>创建层级化的工业资产树，支持组节点和设备节点，灵活定义资产结构</p>
      </div>
      <div class="feature-card">
        <div class="feature-icon">📄</div>
        <h3>设备模板</h3>
        <p>定义可复用的设备模板，通过参数化快速实例化标准设备</p>
      </div>
      <div class="feature-card">
        <div class="feature-icon">🔗</div>
        <h3>数据映射</h3>
        <p>配置 MQTT 主题映射、计算字段和时间窗口聚合</p>
      </div>
      <div class="feature-card feature-card--accent">
        <div class="feature-icon">🧠</div>
        <h3>知识关联</h3>
        <p>将设备与运维手册、工单、图纸等知识资产关联，为 AI 提供上下文</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
</script>

<style lang="scss" scoped>
@import '@/styles/neuronex-variables.scss';

.welcome-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 60px 20px;
  text-align: center;
}

.welcome-icon {
  font-size: 64px;
  margin-bottom: 24px;
}

.welcome-title {
  font-size: 32px;
  font-weight: 600;
  color: $--page-title-color;
  margin-bottom: 16px;
}

.welcome-desc {
  font-size: 16px;
  color: $--text-color-thirdary;
  max-width: 700px;
  margin: 0 auto 48px;
  line-height: 1.6;
}

.feature-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 20px 24px;
  margin-top: 48px;
}

.feature-card {
  padding: 24px 28px;
  background: $--header-bg;
  border: 1px solid $--border-color;
  border-radius: $--border-radius-normal;
  transition: transform 0.3s ease-out, box-shadow 0.3s ease-out, border-color 0.2s ease-out;

  &:hover {
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.08);
    transform: translateY(-2px);
  }

  &--lead {
    grid-column: span 1;
    padding: 28px 32px;
    border-left: 3px solid $--color-primary;
  }

  &--accent {
    border-color: rgba(24, 155, 254, 0.25);
    background: linear-gradient(135deg, $--header-bg 0%, rgba(24, 155, 254, 0.04) 100%);
  }
}

.feature-icon {
  font-size: 40px;
  margin-bottom: 16px;
}

.feature-card h3 {
  font-size: 18px;
  font-weight: 600;
  color: $--page-title-color;
  margin-bottom: 12px;
}

.feature-card p {
  font-size: 14px;
  color: $--text-color-thirdary;
  line-height: 1.6;
}
</style>

