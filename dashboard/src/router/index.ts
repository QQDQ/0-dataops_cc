import { createRouter, createWebHistory, RouteRecordRaw } from 'vue-router';
import Layout from '@/views/layout/Index.vue';
import { getToken } from '@/utils/user';

const routes: Array<RouteRecordRaw> = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { title: '登录', requiresAuth: false },
  },
  {
    path: '/',
    component: Layout,
    redirect: '/m1',
    meta: { requiresAuth: true },
    children: [
      {
        path: 'm1',
        name: 'M1',
        component: () => import('@/views/m1/Index.vue'),
        meta: { title: '工业数据建模', requiresAuth: true },
      },
      {
        path: 'm3',
        name: 'M3',
        component: () => import('@/views/m3/Index.vue'),
        meta: { title: '多模态数据管理', requiresAuth: true },
      },
      {
        path: 'm4',
        name: 'M4',
        component: () => import('@/views/m4/Index.vue'),
        meta: { title: '工作流引擎', requiresAuth: true },
      },
      {
        path: 'm5',
        name: 'M5',
        component: () => import('@/views/m5/Index.vue'),
        meta: { title: '数据分析与可视化', requiresAuth: true },
      },
      {
        path: 'm6',
        name: 'M6',
        component: () => import('@/views/m6/Index.vue'),
        meta: { title: 'AI 运维智能体', requiresAuth: true },
      },
    ],
  },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

// 路由守卫
router.beforeEach((to, _from, next) => {
  const token = getToken();
  const requiresAuth = to.matched.some((record) => record.meta.requiresAuth !== false);

  // 如果访问登录页且已登录，跳转到首页
  if (to.path === '/login' && token) {
    next('/m1');
    return;
  }

  // 如果需要认证但未登录，跳转到登录页
  if (requiresAuth && !token) {
    next({
      path: '/login',
      query: { redirect: to.fullPath }, // 保存原始路径，登录后跳转回去
    });
    return;
  }

  // 其他情况正常跳转
  next();
});

export default router;

