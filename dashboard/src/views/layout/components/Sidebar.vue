<template>
  <div class="sidebar-wrapper" :class="{ 'is-collapse': isSideNavCollapse }">
    <!-- 侧边栏内容 -->
    <div class="base-side-bar">
      <el-menu
        active-text-color="#189bfe"
        router
        :default-active="activeMenu"
        :collapse="isSideNavCollapse"
        :collapse-transition="false"
        background-color="transparent"
        text-color="#4d4d4d"
      >
        <template v-for="(nav, index) in navList" :key="index">
          <!-- 无子菜单的菜单项 -->
          <el-menu-item
            v-if="!nav.subMenus"
            class="nav-item"
            :index="nav.to"
          >
            <div class="nav-item-content">
              <el-icon class="nav-icon">
                <component :is="nav.icon" />
              </el-icon>
              <span class="nav-label">{{ nav.label }}</span>
            </div>
          </el-menu-item>

          <!-- 有子菜单的菜单项 -->
          <el-sub-menu v-else :index="nav.to">
            <template #title>
              <div class="nav-item-content">
                <el-icon class="nav-icon">
                  <component :is="nav.icon" />
                </el-icon>
                <span class="nav-label">{{ nav.label }}</span>
              </div>
            </template>
            <div class="sub-menu-list">
              <el-menu-item
                v-for="(subMenuItem, subIndex) in nav.subMenus"
                :key="subIndex"
                class="nav-item"
                :index="subMenuItem.to"
              >
                <div class="nav-item-content">
                  <span class="nav-label">{{ subMenuItem.label }}</span>
                </div>
              </el-menu-item>
            </div>
          </el-sub-menu>
        </template>
      </el-menu>
    </div>

    <!-- 折叠按钮 -->
    <div
      class="switch-menu-collapse"
      role="button"
      tabindex="0"
      aria-label="折叠侧边栏"
      @click="toggleCollapse"
      @keydown.enter="toggleCollapse"
      @keydown.space.prevent="toggleCollapse"
    >
      <el-icon class="collapse-button">
        <DArrowLeft v-if="!isSideNavCollapse"></DArrowLeft>
        <DArrowRight v-else></DArrowRight>
      </el-icon>
      <span class="collapse-label">折叠</span>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed } from 'vue';
import { useRoute } from 'vue-router';
import { useStore } from 'vuex';
import {
  DataAnalysis,
  Folder,
  Operation,
  DataLine,
  MagicStick,
  DArrowLeft,
  DArrowRight,
} from '@element-plus/icons-vue';

const $route = useRoute();
const $store = useStore();

// 侧边栏折叠状态
const isSideNavCollapse = computed(() => $store.state.isSideNavCollapse);

// 当前激活的菜单
const activeMenu = computed(() => {
  const path = $route.path;
  // 匹配子路由到对应的菜单项
  if (path.startsWith('/m1')) return '/m1';
  if (path.startsWith('/m3')) return '/m3';
  if (path.startsWith('/m4')) return '/m4';
  if (path.startsWith('/m5')) return '/m5';
  if (path.startsWith('/m6')) return '/m6';
  return path;
});

// 导航菜单配置
const navList = computed(() => {
  const navs = [
    {
      to: '/m1',
      label: '工业数据建模',
      icon: DataAnalysis,
    },
    {
      to: '/m3',
      label: '多模态数据管理',
      icon: Folder,
    },
    {
      to: '/m4',
      label: '工作流引擎',
      icon: Operation,
    },
    {
      to: '/m5',
      label: '数据分析与可视化',
      icon: DataLine,
    },
    {
      to: '/m6',
      label: 'AI 运维智能体',
      icon: MagicStick,
    },
  ];
  return navs;
});

// 切换折叠状态
const toggleCollapse = () => {
  $store.commit('SET_SIDE_NAV_COLLAPSE', !isSideNavCollapse.value);
};
</script>

<style lang="scss" scoped>
@import '@/styles/neuronex-variables.scss';

.sidebar-wrapper {
  width: $--left-aside-width;
  height: 100%;
  background-color: $--left-aside-bg;
  border-right: 1px solid $--border-color;
  display: flex;
  flex-direction: column;
  transition: width 0.3s;
  overflow: hidden;

  &.is-collapse {
    width: 64px !important;

    .base-side-bar {
      padding: 12px 8px 8px;

      .el-sub-menu__title {
        padding: 0 15px !important;
      }

      .nav-label {
        display: none;
      }

      .nav-item-content {
        justify-content: center;
        span {
          padding-right: 0px;
        }
      }
    }

    .switch-menu-collapse {
      justify-content: center;
      padding-left: 0;

      .collapse-label {
        display: none;
      }
    }
  }

  .base-side-bar {
    flex: 1;
    min-height: 0;
    background-color: transparent;
    overflow-y: auto;
    border: none;
    padding: 12px 24px 24px;

    // 菜单项和子菜单标题样式
    :deep(.nav-item),
    :deep(.el-sub-menu__title) {
      height: 32px;
      margin-bottom: 12px;
      border-radius: $--border-radius-small;

      .el-sub-menu__icon-arrow {
        right: 6px !important;
        color: $--regular-text;
      }
    }

    :deep(.el-sub-menu__title) {
      padding-left: 6px !important;
      font-weight: 600;
      border-radius: $--border-radius-small;
    }

    :deep(.nav-item) {
      min-width: auto;
      padding-left: 24px;
      border-radius: $--border-radius-small;

      &.is-active {
        background-color: $--menu-active-bg-color;
        .nav-label,
        .nav-icon {
          color: $--color-primary;
          font-weight: 600;
        }
      }
    }

    .nav-label {
      display: block;
      padding-right: 20px;
    }

    .nav-item-content {
      display: flex;
      align-items: center;
      height: 100%;
      line-height: 1;
      text-decoration: none;

      .nav-icon {
        margin-right: 8px;
        width: 16px;
        height: 16px;
      }

      span {
        display: inline-block;
        vertical-align: top;
        padding-top: 12px;
        padding-bottom: 12px;
        padding-right: 16px;
        font-size: 14px;
        color: $--regular-text;
      }
    }

    :deep(.el-menu) {
      background-color: transparent;
      border-right: none;
    }

    // 子菜单样式
    .sub-menu-list {
      background-color: transparent;
    }
  }

  // 折叠按钮
  .switch-menu-collapse {
    height: 40px;
    padding: 0 24px;
    display: flex;
    flex-direction: row;
    align-items: center;
    gap: 8px;
    cursor: pointer;
    border-top: 1px solid $--border-color;
    transition: background-color 0.2s;

    &:hover {
      background-color: #f5f5f5;
    }

    &:focus-visible {
      outline: 2px solid $--color-primary;
      outline-offset: -2px;
    }

    .collapse-button {
      flex-shrink: 0;
      padding: 0 4px;
      height: auto;
      line-height: normal;
      font-size: 18px;
      color: $--regular-text;
    }

    .collapse-label {
      font-size: 12px;
      color: $--text-color-thirdary;
      white-space: nowrap;
    }
  }

  // 滚动条样式
  .base-side-bar::-webkit-scrollbar {
    width: 4px;
  }

  .base-side-bar::-webkit-scrollbar-track {
    background: transparent;
  }

  .base-side-bar::-webkit-scrollbar-thumb {
    background: rgba(0, 0, 0, 0.1);
    border-radius: 2px;
  }

  .base-side-bar::-webkit-scrollbar-thumb:hover {
    background: rgba(0, 0, 0, 0.2);
  }
}
</style>
