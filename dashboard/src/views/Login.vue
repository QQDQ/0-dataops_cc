<template>
  <div class="login-page">
    <div class="container">
      <el-card shadow="never" class="login-card">
        <div class="login-main">
          <div class="img-logo">
            <img src="@/assets/images/logo.png" alt="EMQX DataOps" />
          </div>
          <h2 class="login-title">EMQX DataOps</h2>
          <el-form ref="loginFormRef" :model="loginForm" :rules="rules" @keyup.enter="handleLogin">
            <el-form-item label="用户名" prop="username" required>
              <el-input
                v-model.trim="loginForm.username"
                type="text"
                placeholder="请输入用户名"
                size="large"
                :prefix-icon="User"
                aria-label="用户名"
              />
            </el-form-item>
            <el-form-item label="密码" prop="password" required>
              <el-input
                v-model="loginForm.password"
                type="password"
                placeholder="请输入密码"
                size="large"
                show-password
                :prefix-icon="Lock"
              />
            </el-form-item>
            <el-button
              class="login-button"
              type="primary"
              size="large"
              :loading="loading"
              @click="handleLogin"
            >
              登录
            </el-button>
          </el-form>
        </div>
      </el-card>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { ElMessage, type FormInstance, type FormRules } from 'element-plus';
import { User, Lock } from '@element-plus/icons-vue';
import { login as apiLogin } from '@/api/auth';
import { setToken, setUserInfo } from '@/utils/user';

const router = useRouter();
const route = useRoute();

const loginFormRef = ref<FormInstance>();
const loading = ref(false);

const loginForm = reactive({
  username: '',
  password: '',
});

const rules: FormRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
  ],
};

const handleLogin = async () => {
  if (!loginFormRef.value) return;

  try {
    await loginFormRef.value.validate();
    loading.value = true;

    const data = await apiLogin({
      username: loginForm.username,
      password: loginForm.password,
    });

    // 只有成功才会执行到这里
    // 保存 token 和用户信息
    setToken(data.token);
    setUserInfo(data.user);

    ElMessage.success('登录成功');

    // 跳转到目标页面或首页（m1）
    const redirect = (route.query.redirect as string) || '/m1';
    router.push(redirect);
  } catch (error) {
    // ⚠️ 关键：登录失败会在这里被捕获，不会执行跳转
    // 错误消息已经在拦截器中显示了
    console.error('[Login] 登录失败:', error);
  } finally {
    loading.value = false;
  }
};
</script>

<style lang="scss" scoped>
@import '@/styles/neuronex-variables.scss';

.login-page {
  position: fixed;
  top: 0;
  left: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  background: linear-gradient(135deg, $--login-bg-start 0%, $--login-bg-end 100%);
  overflow: hidden;
}

.container {
  width: 100%;
  max-width: 420px;
  padding: 0 16px;
}

.login-card {
  border-radius: 12px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  background: $--header-bg;

  :deep(.el-card__body) {
    padding: 48px 40px;
  }
}

.login-main {
  .img-logo {
    text-align: center;
    margin-bottom: 16px;

    img {
      height: 48px;
      width: auto;
    }
  }

  .login-title {
    text-align: center;
    font-size: 24px;
    font-weight: 600;
    color: $--page-title-color;
    margin: 0 0 32px 0;
  }

  .el-form-item {
    margin-bottom: 24px;
  }

  .el-input {
    :deep(.el-input__wrapper) {
      padding: 12px 16px;
      border-radius: 8px;
    }
  }

  .login-button {
    width: 100%;
    margin-top: 8px;
    height: 44px;
    font-size: 16px;
    font-weight: 500;
    border-radius: 8px;
  }
}
</style>

