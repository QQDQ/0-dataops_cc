import { createApp } from 'vue';
import ElementPlus from 'element-plus';
import 'element-plus/dist/index.css';
import * as ElementPlusIconsVue from '@element-plus/icons-vue';
import App from './App.vue';
import router from './router';
import store from './store';
import i18n from './i18n';
import './styles/index.scss';
import { setupMock } from './mock';

// 初始化 Mock 服务（仅在开发环境或明确启用时）
if (import.meta.env.DEV || import.meta.env.VITE_ENABLE_MOCK === 'true') {
  setupMock();
}

const app = createApp(App);

// 注册所有 Element Plus 图标
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component);
}

app.use(ElementPlus);
app.use(router);
app.use(store);
app.use(i18n);

app.mount('#app');

