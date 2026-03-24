<template>
  <div class="header-container">
    <div class="header-left">
      <!-- Logo -->
      <div class="logo">
        <img src="@/assets/images/logo.png" alt="EMQX DataOps" class="logo-img" />
        <span class="logo-text">EMQX DataOps</span>
      </div>
    </div>
    
    <div class="header-right">
      <!-- 用户下拉菜单 -->
      <el-dropdown class="user-dropdown" @command="handleCommand">
        <span class="user-info">
          <el-avatar :size="28" class="header-avatar">
            {{ userInitial }}
          </el-avatar>
          <span class="username">{{ currentUser.name }}</span>
          <el-icon class="dropdown-icon">
            <ArrowDown />
          </el-icon>
        </span>
        <template #dropdown>
          <el-dropdown-menu class="header-menu">
            <el-dropdown-item command="profile">
              <el-icon><User /></el-icon>
              <span>个人设置</span>
            </el-dropdown-item>
            <el-dropdown-item divided command="logout">
              <el-icon><SwitchButton /></el-icon>
              <span>退出登录</span>
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useRouter } from 'vue-router';
import { useStore } from 'vuex';
import { ElMessage, ElMessageBox } from 'element-plus';
import { ArrowDown, User, SwitchButton } from '@element-plus/icons-vue';
import { logout as clearUserData } from '@/utils/user';
import { logout as apiLogout } from '@/api/auth';

const $router = useRouter();
const $store = useStore();

// 当前用户信息
const currentUser = computed(() => $store.state.currentUser);

// 用户名首字母
const userInitial = computed(() => {
  const name = currentUser.value.name || 'U';
  return name.charAt(0).toUpperCase();
});

// 处理下拉菜单命令
const handleCommand = (command: string) => {
  switch (command) {
    case 'profile':
      // 跳转到个人设置页面
      // $router.push('/profile');
      ElMessage.info('个人设置功能开发中');
      break;
    case 'logout':
      // 退出登录逻辑
      handleLogout();
      break;
    default:
      break;
  }
};

// 退出登录
const handleLogout = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要退出登录吗？',
      '提示',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    );

    // 调用后端登出接口（可选，后端可能只是客户端删除 token）
    try {
      await apiLogout();
    } catch (error) {
      // 即使后端登出失败，也继续清除本地数据
      console.warn('[Logout] 后端登出接口调用失败，继续清除本地数据:', error);
    }

    // 清除本地用户信息和token
    clearUserData();

    // 清除Vuex中的用户状态（如果有的话）
    // $store.commit('LOGOUT');

    // 跳转到登录页
    $router.push('/login');

    ElMessage.success('已退出登录');
  } catch (error) {
    // 用户取消退出，不做任何操作
    if (error !== 'cancel') {
      console.error('[Logout] 退出登录失败:', error);
    }
  }
};
</script>

<style lang="scss" scoped>
@import '@/styles/neuronex-variables.scss';

.header-container {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  height: $--header-height;
  background: $--header-bg;
  border-bottom: 1px solid $--border-color;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  z-index: 10;
}

.header-left {
  display: flex;
  align-items: center;
}

.logo {
  display: flex;
  align-items: center;
  gap: 12px;
  cursor: pointer;
  transition: opacity 0.3s;

  &:hover {
    opacity: 0.85;
  }

  .logo-img {
    height: 26px;
    width: auto;
  }

  .logo-text {
    font-size: 18px;
    font-weight: 600;
    color: $--text-color-firstary;
    letter-spacing: 0.5px;
  }
}

.header-right {
  display: flex;
  align-items: center;
}

.header-avatar {
  background-color: $--color-primary !important;
}

.user-dropdown {
  cursor: pointer;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 4px 12px;
  border-radius: 8px;
  transition: background-color 0.2s;
  
  &:hover {
    background-color: rgba(0, 0, 0, 0.05);
  }

  .username {
    font-size: 14px;
    color: $--text-color-secondary;
    font-weight: 500;
  }

  .dropdown-icon {
    color: $--text-color-thirdary;
    font-size: 12px;
    transition: transform 0.3s;
  }
}

// 下拉菜单样式
:deep(.header-menu) {
  width: 160px;
  margin-top: 8px;

  .el-dropdown-menu__item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 10px 16px;
    font-size: 14px;

    .el-icon {
      font-size: 16px;
      color: $--text-color-thirdary;
    }

    &:hover {
      background-color: rgba(24, 155, 254, 0.1);
      
      .el-icon {
        color: $--color-primary;
      }
    }
  }
}
</style>
