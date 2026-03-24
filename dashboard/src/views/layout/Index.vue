<template>
  <div class="layout-container">
    <a href="#main-content" class="skip-link">跳到主内容</a>
    <header class="layout-header" role="banner">
      <Header />
    </header>
    <div class="layout-main">
      <nav class="layout-nav" aria-label="主导航">
        <Sidebar />
      </nav>
      <main id="main-content" class="layout-content" role="main" tabindex="-1">
        <router-view v-slot="{ Component }">
          <transition name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import Header from './components/Header.vue';
import Sidebar from './components/Sidebar.vue';
</script>

<style lang="scss" scoped>
@import '@/styles/neuronex-variables.scss';

.layout-container {
  height: 100vh;
  width: 100vw;
  display: flex;
  flex-direction: column;
  background: $--content-bg-color;
  overflow: hidden;
  position: relative;
}

.skip-link {
  position: absolute;
  top: -100px;
  left: 16px;
  z-index: 9999;
  padding: 8px 16px;
  background: $--color-primary;
  color: $--white-text-color;
  border-radius: $--border-radius-small;
  font-size: 14px;
  text-decoration: none;
  transition: top 0.2s ease;

  &:focus {
    top: 16px;
    outline: 2px solid $--color-primary;
    outline-offset: 2px;
  }
}

.layout-header {
  flex-shrink: 0;
}

.layout-main {
  flex: 1;
  display: flex;
  overflow: hidden;
  margin-top: $--header-height;
  min-height: 0;
}

.layout-nav {
  height: 100%;
  flex-shrink: 0;
}

.layout-content {
  flex: 1;
  overflow: auto;
  background: $--content-bg-color;
  padding: 20px;
  padding-top: 20px;

  // 内容区：流动宽度，仅限制最大宽度，小屏可正常使用
  .base-content {
    width: 100%;
    max-width: 1280px;
    margin: 0 auto;
  }
}
</style>

